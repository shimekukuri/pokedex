package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello World   ",
			expected: []string{"hello", "world"},
		},
	}

	for _, e := range cases {
		actual := cleanInput(e.input)

		for i := range actual {
			word := actual[i]
			expectedWord := e.expected[i]

			if word != expectedWord {
				t.Error("Failed")
			}
		}
	}
}
