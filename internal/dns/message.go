package dns

import "fmt"

type Message struct {
	Header    *Header
	Questions []*Question
}

func (m Message) PrettyPrint() {
	fmt.Println("pretty printing msg")
	m.Header.PrettyPrint()

	fmt.Printf("%d question(s):\n", len(m.Questions))
	for _, q := range m.Questions {
		q.PrettyPrint()
	}
}

func ParseMessageFromBytes(buf []byte) (*Message, error) {
	header, err := CreateHeaderFromBytes(buf)
	if err != nil {
		return nil, err
	}

	questions, err := ParseQuestionsFromBytes(buf[HeaderByteCount:], header.NumberOfQuestions)

	return &Message{Header: header, Questions: questions}, nil
}
