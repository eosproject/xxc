package hyper

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/eosproject/xxc/internal/helpers"
)

type SequenceType int

const (
	UnknownSequence     SequenceType = 0
	StatementSequence   SequenceType = 1 //   a  b  c  ;
	BlockSequence       SequenceType = 2 // { a; b; c; } (also { a; b{} c{} })
	ArgsSequence        SequenceType = 3 // ( a, b, c, )
	InitializerSequence SequenceType = 4 // { a, b, c, }
	ArraySequence       SequenceType = 5 // [ a, b, c, ]
	TemplateSequence    SequenceType = 6 // < a, b, c, >
	TagSequence         SequenceType = 7 // [[ a, b, c, ]]
	RootSequence        SequenceType = 8
)

func (t SequenceType) MarshalJSON() (res []byte, err error) {
	switch t {
	case UnknownSequence:
		return []byte("\"unknown_sequence\""), nil
	case RootSequence:
		return []byte("\"root_sequence\""), nil
	case StatementSequence:
		return []byte("\"statement_sequence\""), nil
	case BlockSequence:
		return []byte("\"block_sequence\""), nil
	case ArgsSequence:
		return []byte("\"args_sequence\""), nil
	case InitializerSequence:
		return []byte("\"initializer_sequence\""), nil
	case ArraySequence:
		return []byte("\"array_sequence\""), nil
	case TemplateSequence:
		return []byte("\"template_sequence\""), nil
	case TagSequence:
		return []byte("\"tag_sequence\""), nil
	}

	return nil, fmt.Errorf("unexpected token type: %d", t)
}

func (t *SequenceType) UnmarshalJSON(data []byte) (err error) {
	switch string(data) {
	case "\"unknown_sequence\"":
		*t = UnknownSequence
	case "\"statement_sequence\"":
		*t = StatementSequence
	case "\"block_sequence\"":
		*t = BlockSequence
	case "\"args_sequence\"":
		*t = ArgsSequence
	case "\"initializer_sequence\"":
		*t = InitializerSequence
	case "\"array_sequence\"":
		*t = ArraySequence
	case "\"template_sequence\"":
		*t = TemplateSequence
	case "\"tag_sequence\"":
		*t = TagSequence
	default:
		return fmt.Errorf("unknown sequence type: %s", data)
	}

	return nil
}

type Sequence struct {
	Tokens []Quant      `json:"sequence,omitempty"`
	Type   SequenceType `json:"type"`

	Opening Token  `json:"opening"` // either opening brace or first token of stmt
	Closing *Token `json:"closing"` // either closing brace or ;
}

type Quant struct {
	*Token
	*Sequence
}

func (q Quant) MarshalJSON() ([]byte, error) {
	if q.Token != nil {
		if q.Sequence != nil {
			return nil, errors.New("both token and sequence impossible to be defined in quant")
		}

		return json.Marshal(q.Token) //nolint:wrapcheck
	} else if q.Sequence != nil {
		return json.Marshal(q.Sequence) //nolint:wrapcheck
	}

	return []byte("{}"), nil
}

func conditionalGetFoldingPair(token string) (closeMatch string, stype SequenceType) {
	switch token {
	case "[[":
		return "]]", TagSequence
	case "[":
		return "]", ArraySequence
	case "(":
		return ")", ArgsSequence
	case "{":
		return "}", BlockSequence

		// case "<":
		// 	return ">", TemplateSequence
	}

	return "", UnknownSequence
}

type sequencorNode struct {
	closeMatch string
	sequence   *Sequence
}

type Sequencor struct {
	state helpers.Stack[sequencorNode]
}

func (s *Sequencor) Feed(tokens []Token) {
	if s.state.Leading() == nil {
		s.state.Push(sequencorNode{
			sequence: &Sequence{Type: RootSequence},
		})
	}

	for _, v := range tokens {
		leading := s.state.Leading()

		if v.Type == TokenOperator {
			closeMatch, stype := conditionalGetFoldingPair(v.Token)
			if closeMatch != "" {
				s.state.Push(sequencorNode{
					closeMatch: closeMatch,
					sequence:   &Sequence{Type: stype, Opening: v},
				})

				continue
			} else if leading.closeMatch == v.Token {
				seq := s.state.MustPop()
				seq.sequence.Closing = &v
				leading = s.state.Leading()

				if len(seq.sequence.Tokens) > 0 {
					leading.sequence.Tokens = append(leading.sequence.Tokens, Quant{Sequence: seq.sequence})
				}

				continue
			}
		}

		leading.sequence.Tokens = append(leading.sequence.Tokens, Quant{Token: &v})
	}

	if seq := s.state.Leading().sequence; seq.Type == StatementSequence && len(seq.Tokens) == 0 {
		s.state.MustPop()
	}
}

type SequencorError struct {
	Token Token
	Msg   string
}

func (t SequencorError) GetToken() Token {
	return t.Token
}
func (t SequencorError) BareMsg() string {
	return t.Msg
}
func (p SequencorError) Error() string {
	return fmt.Sprintf("%s \"%s\" at %d:%d", p.Msg, p.Token.Token, p.Token.Line, p.Token.Column)
}

func (s *Sequencor) AcquireRoot() (root *Sequence, errs []*SequencorError) {
	if s.state.Empty() {
		return nil, []*SequencorError{{Token: Token{}, Msg: "no data found"}}
	}

	edgeNode := s.state.MustPop()

	for !s.state.Empty() {
		errs = append(errs, &SequencorError{Token: edgeNode.sequence.Opening, Msg: "unmatched opening bracket"})
		edgeNode = s.state.MustPop()
	}
	root = edgeNode.sequence

	return root, errs
}
