package dns

import (
	"fmt"
	"gordns/internal/utils"
	"strings"
)

type Question struct {
	Name  string // QNAME
	Type  uint16 // QTYPE
	Class uint16 // QCLASS
}

func (q Question) PrettyPrint() {
	fmt.Printf("%s %d %d\n", q.Name, q.Type, q.Class)
}

func ParseQuestionsFromBytes(buf []byte, expectedQuestionCount uint16) ([]*Question, error) {
	var questions []*Question

	offset := 0

	for len(questions) != int(expectedQuestionCount) && offset < len(buf) {

		var labels []string

		for buf[offset] != 0 {
			labelLength := buf[offset]

			labelStart := offset + 1 // the offset itself contains the label length
			labelEnd := offset + int(labelLength) + 1

			labels = append(labels, string(buf[labelStart:labelEnd]))
			offset += int(labelLength) + 1
		}

		questions = append(questions, &Question{
			Name:  strings.Join(labels, "."),
			Type:  utils.Uint16FromTwoBytes(buf[offset+1], buf[offset+2]),
			Class: utils.Uint16FromTwoBytes(buf[offset+3], buf[offset+4]),
		})

		// o = 00 (NUL terminating previous label)
		// o + 1 = type
		// o + 2 = type
		// o + 3 = class
		// o + 4 = class
		// o + 5 = start of next name
		offset += 5 // 1 byte for the NULL terminating labels, 4 bytes for QTYPE/QCLASS
	}

	var err error

	if len(questions) != int(expectedQuestionCount) {
		err = fmt.Errorf("expected %d questions, got %d", expectedQuestionCount, len(questions))
	}

	return questions, err
}
