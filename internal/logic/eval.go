package logic

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"

	"github.com/gen2brain/webp"
	"github.com/pkg/errors"
	"github.com/rprtr258/xerr"

	"github.com/rprtr258/twitch-emotes-modifier-plugin/modifiers"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository"
	"github.com/rprtr258/twitch-emotes-modifier-plugin/repository/seventv"
)

// DefaultUserID is the 7tv user whose emote set is searched for emote names.
const DefaultUserID = "01FGH31ADR00047CPSV86K53E0"

var seventvRepo = seventv.Repository{}

// hash computes the content-addressed cache key of an intermediate emote.
// The key format is an on-disk contract: it must not change, or every
// existing cache file and committed example image is invalidated.
func hash(request string) string {
	h := sha1.New()
	h.Write([]byte(request))
	return hex.EncodeToString(h.Sum(nil))
}

type stack struct {
	store repository.EmotesRepository
	trace *previewTrace
	chat  bool
	elems []token
	err   error
}

func newStack() stack {
	return stack{
		elems: nil,
		err:   nil,
	}
}

func (s stack) Err() error {
	return s.err
}

func (s stack) len() int {
	if s.err != nil {
		return 0
	}

	return len(s.elems)
}

func (s *stack) push(elem token) {
	if s.err != nil {
		return
	}

	s.elems = append(s.elems, elem)
}

func (s *stack) pop() token {
	if s.err != nil {
		return nil
	}

	if len(s.elems) == 0 {
		s.err = errors.New("tried to pop from empty stack")
		return nil
	}

	res := s.elems[len(s.elems)-1]
	s.elems = s.elems[:len(s.elems)-1]
	return res
}

func (s *stack) popNum() float64 {
	if s.err != nil {
		return 0
	}

	if len(s.elems) == 0 {
		s.err = errors.New("tried to pop number from empty stack")
		return 0
	}

	switch res := s.pop().(type) {
	case floatToken:
		return float64(res)
	default:
		xerr.AppendInto(&s.err, xerr.New(
			xerr.Message("tried to pop num"),
			xerr.Fields{"got": res},
		))
		return 0
	}
}

func (s *stack) popEmote() token {
	arg := s.pop()
	switch arg.(type) {
	case seventvEmoteToken, intermediateEmoteToken:
		return arg
	default:
		s.err = xerr.New(
			xerr.Message("expected emote on stack"),
			xerr.Fields{"got": arg},
		)
		return nil
	}
}

func (s *stack) emote(userID string, emoteToken token) (*webp.WEBP, error) {
	var emoteID string
	switch tok := emoteToken.(type) {
	case intermediateEmoteToken:
		emoteID = string(tok)
	case seventvEmoteToken:
		var err error
		emoteID, err = seventvRepo.GetEmoteID(userID, string(tok))
		if err != nil {
			return nil, err
		}

		if !s.store.IsCached(emoteID) {
			data, err := seventvRepo.Download7tvEmote(emoteID)
			if err != nil {
				return nil, err
			}

			if err := s.store.SaveRaw(data, emoteID); err != nil {
				return nil, err
			}
		}
	default:
		return nil, xerr.New(
			xerr.Message("unexpected emote token type"),
			xerr.Fields{"token": tok},
		)
	}

	return s.store.LoadObject(emoteID)
}

type opFunc func(userID string, s *stack, name modifierToken) error

// apply runs an emote-producing modifier: pops the operands, computes the
// content-addressed cache key, evaluates the modifier on cache miss, and
// pushes the intermediate id back on the stack.
func apply(
	userID string,
	s *stack,
	name modifierToken,
	pop func(*stack, modifierToken) ([]token, string),
	run func(args []token, imgs []*webp.WEBP) (*webp.WEBP, error),
) error {
	args, key := pop(s, name)
	if err := s.Err(); err != nil {
		return err
	}

	newEmote := hash(key)
	if !s.store.IsCached(newEmote) {
		// only emote operands need loading; e.g. linear modifiers also pop a
		// float coefficient that is passed through to the run function
		imgs := make([]*webp.WEBP, 0, len(args))
		for _, arg := range args {
			switch arg.(type) {
			case seventvEmoteToken, intermediateEmoteToken:
				img, err := s.emote(userID, arg)
				if err != nil {
					return err
				}
				imgs = append(imgs, img)
			}
		}

		if s.chat {
			if err := checkChatSize(name, args, imgs); err != nil {
				return err
			}
		}

		enc, err := run(args, imgs)
		if err != nil {
			if s.chat {
				return err
			}
			return xerr.New(
				xerr.Errors{err},
				xerr.Fields{"modifier": name},
			)
		}

		if err := s.store.SaveObject(enc, newEmote); err != nil {
			return err
		}
	}

	s.push(intermediateEmoteToken(newEmote))

	return nil
}

// Keep the original separators in cache keys for existing images.
func popUnary(s *stack, name modifierToken) ([]token, string) {
	arg := s.popEmote()
	return []token{arg}, fmt.Sprintf("%s>%s", arg, name)
}

func popLinear(s *stack, name modifierToken) ([]token, string) {
	arg := s.popEmote()
	coeff := s.popNum()
	return []token{arg, floatToken(coeff)}, fmt.Sprintf("%s>%s%f", arg, name, coeff)
}

func popBinary(s *stack, name modifierToken) ([]token, string) {
	second := s.popEmote()
	first := s.popEmote()
	return []token{first, second}, fmt.Sprintf("%s,%s>%s", first, second, name)
}

func unaryOp(fn func(*webp.WEBP) (*webp.WEBP, error)) opFunc {
	return func(userID string, s *stack, name modifierToken) error {
		return apply(userID, s, name, popUnary, func(_ []token, imgs []*webp.WEBP) (*webp.WEBP, error) {
			return fn(imgs[0])
		})
	}
}

func linearOp(fn func(*webp.WEBP, float64) (*webp.WEBP, error)) opFunc {
	return func(userID string, s *stack, name modifierToken) error {
		return apply(userID, s, name, popLinear, func(args []token, imgs []*webp.WEBP) (*webp.WEBP, error) {
			return fn(imgs[0], float64(args[1].(floatToken)))
		})
	}
}

func binaryOp(fn func(a, b *webp.WEBP) (*webp.WEBP, error)) opFunc {
	return func(userID string, s *stack, name modifierToken) error {
		return apply(userID, s, name, popBinary, func(_ []token, imgs []*webp.WEBP) (*webp.WEBP, error) {
			return fn(imgs[0], imgs[1])
		})
	}
}

// fixedScale bakes a constant scale factor into a scaling modifier.
func fixedScale(
	fn func(*webp.WEBP, float64) (*webp.WEBP, error),
	scale float64,
) func(*webp.WEBP) (*webp.WEBP, error) {
	return func(in *webp.WEBP) (*webp.WEBP, error) {
		return fn(in, scale)
	}
}

// opTable maps every emote-producing modifier to how it pops its operands
// and applies the transform. Adding a modifier means adding a function in
// the modifiers package and one entry here.
var opTable = map[modifierToken]opFunc{
	"revx":     unaryOp(modifiers.ReverseX),
	"revy":     unaryOp(modifiers.ReverseY),
	"revt":     unaryOp(modifiers.ReverseT),
	"gray":     unaryOp(modifiers.Gray),
	"shake":    unaryOp(modifiers.Shake),
	"slide_in": unaryOp(modifiers.SlideIn),
	"rave":     unaryOp(modifiers.Rave),
	"scalex":   linearOp(modifiers.ScaleX),
	"scaley":   linearOp(modifiers.ScaleY),
	"scalet":   linearOp(modifiers.ScaleT),
	"iscalex":  unaryOp(fixedScale(modifiers.ScaleX, 2.0)),
	"iscaley":  unaryOp(fixedScale(modifiers.ScaleY, 2.0)),
	"iscalet":  unaryOp(fixedScale(modifiers.ScaleT, 2.0)),
	"dscalex":  unaryOp(fixedScale(modifiers.ScaleX, 0.5)),
	"dscaley":  unaryOp(fixedScale(modifiers.ScaleY, 0.5)),
	"dscalet":  unaryOp(fixedScale(modifiers.ScaleT, 0.5)),
	"over":     binaryOp(modifiers.Over),
	"stackx":   binaryOp(modifiers.StackX),
	"stacky":   binaryOp(modifiers.StackY),
	"stackt":   binaryOp(modifiers.StackT),
}

// ProcessQuery evaluates a stack-language query and returns the id of the
// resulting cached emote.
func ProcessQuery(userID string, tokens []token) (string, error) {
	return processQuery(userID, tokens, newStack())
}

func processQuery(userID string, tokens []token, stack stack) (string, error) {
	for i, rawToken := range tokens {
		switch token := rawToken.(type) {
		case seventvEmoteToken, intermediateEmoteToken, floatToken:
			stack.push(token)
		case modifierToken:
			switch token {
			case "dup":
				item := stack.pop()
				stack.push(item)
				stack.push(item)
			case "swap":
				first := stack.pop()
				second := stack.pop()
				stack.push(first)
				stack.push(second)
			default:
				op, ok := opTable[token]
				if !ok {
					return "", xerr.New(
						xerr.Message("unknown modifier"),
						xerr.Fields{"token": token},
					)
				}

				if err := op(userID, &stack, token); err != nil {
					if stack.chat {
						return "", errors.Wrap(err, string(token))
					}
					return "", err
				}
			}
		default:
			return "", xerr.New(
				xerr.Message("unknown token type"),
				xerr.Fields{"token": token},
			)
		}
		if stack.trace != nil && stack.Err() == nil {
			stack.trace.record(i, rawToken, stack.elems)
		}
	}

	if err := stack.Err(); err != nil {
		return "", err
	}

	if stack.len() != 1 {
		if stack.chat {
			return "", errors.Errorf("expected one result, but %d items remain on the stack", stack.len())
		}
		return "", errors.Errorf("stack has more than single item (or none): %v", stack)
	}

	top := stack.pop()
	res, ok := top.(intermediateEmoteToken)
	if !ok {
		return "", xerr.New(
			xerr.Message("result is not intermediate token"),
			xerr.Fields{"result": top},
		)
	}

	return string(res), nil
}
