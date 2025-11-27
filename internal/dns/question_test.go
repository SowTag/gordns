package dns

import (
	"reflect"
	"testing"
)

func TestParseQuestionsFromBytes(t *testing.T) {
	t.Run("no questions", func(t *testing.T) {
		var buf []byte
		questions, err := ParseQuestionsFromBytes(buf, 0)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(questions) != 0 {
			t.Fatalf("expected 0 questions, got %d", len(questions))
		}
	})

	t.Run("one question", func(t *testing.T) {
		// google.com, type A, class IN
		buf := []byte{
			// Name: google.com
			0x06, 'g', 'o', 'o', 'g', 'l', 'e',
			0x03, 'c', 'o', 'm',
			0x00,
			// Type: A (1)
			0x00, 0x01,
			// Class: IN (1)
			0x00, 0x01,
		}
		questions, err := ParseQuestionsFromBytes(buf, 1)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(questions) != 1 {
			t.Fatalf("expected 1 question, got %d", len(questions))
		}
		expected := &Question{
			Name:  "google.com",
			Type:  1,
			Class: 1,
		}
		if !reflect.DeepEqual(questions[0], expected) {
			t.Errorf("expected question %+v, got %+v", expected, questions[0])
		}
	})

	t.Run("multiple questions", func(t *testing.T) {
		// google.com, type A, class IN
		// example.com, type A, class IN
		buf := []byte{
			// Name: google.com
			0x06, 'g', 'o', 'o', 'g', 'l', 'e',
			0x03, 'c', 'o', 'm',
			0x00,
			// Type: A (1)
			0x00, 0x01,
			// Class: IN (1)
			0x00, 0x01,

			// Name: example.com
			0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e',
			0x03, 'c', 'o', 'm',
			0x00,
			// Type: A (1)
			0x00, 0x01,
			// Class: IN (1)
			0x00, 0x01,
		}
		questions, err := ParseQuestionsFromBytes(buf, 2)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if len(questions) != 2 {
			t.Fatalf("expected 2 questions, got %d", len(questions))
		}
		expected := []*Question{
			{
				Name:  "google.com",
				Type:  1,
				Class: 1,
			},
			{
				Name:  "example.com",
				Type:  1,
				Class: 1,
			},
		}
		if !reflect.DeepEqual(questions, expected) {
			t.Errorf("expected questions %+v, got %+v", expected, questions)
		}
	})

	t.Run("more expected questions sent in header than in buffer", func(t *testing.T) {
		// google.com, type A, class IN
		expectedQuestionCount := 1
		buf := []byte{
			// Name: google.com
			0x06, 'g', 'o', 'o', 'g', 'l', 'e',
			0x03, 'c', 'o', 'm',
			0x00,
			// Type: A (1)
			0x00, 0x01,
			// Class: IN (1)
			0x00, 0x01,
		}

		questions, err := ParseQuestionsFromBytes(buf, 2)

		if err == nil {
			t.Fatalf("expected error, got nil")
		}

		if len(questions) != expectedQuestionCount {
			t.Fatalf("expected %d question(s) returned, got %d questions", expectedQuestionCount, len(questions))
		}

	})
}
