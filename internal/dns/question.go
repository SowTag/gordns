package dns

import (
	"fmt"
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
	fmt.Printf("parsing question buffer: %x\n", buf)

	var questions []*Question

	offset := 0

	for len(questions) != int(expectedQuestionCount) {

		var labels []string

		for buf[offset] != 0 {
			labelLength := buf[offset]

			fmt.Println("Label length:", labelLength)

			labelStart := offset + 1 // the offset itself contains the label length
			labelEnd := offset + int(labelLength) + 1

			labels = append(labels, string(buf[labelStart:labelEnd]))
			offset += int(labelLength) + 1
		}

		questions = append(questions, &Question{
			Name: strings.Join(labels, "."),
		})

	}

	return questions, nil
}
