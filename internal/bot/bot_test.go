package bot

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestTrimCommandName(t *testing.T) {
	cases := []struct {
		input  string
		result string
	}{
		{"", ""},
		{"text", "text"},
		{" some text ", " some text "},
		{"/help", ""},
		{"/монета@botName", ""},
		{"/google поисковый запрос", "поисковый запрос"},
		{"/youtube@botName запрос", "запрос"},
	}

	for _, testCase := range cases {
		t.Run(testCase.input, func(t *testing.T) {
			res := trimCommandName(testCase.input)
			require.Equal(t, testCase.result, res)
		})
	}
}
