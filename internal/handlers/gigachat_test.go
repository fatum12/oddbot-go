package handlers

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGigaChatFindImageID(t *testing.T) {
	cases := []struct {
		input  string
		result string
		err    error
	}{
		{
			input:  "",
			result: "",
		},
		{
			input:  "Какой-то текст",
			result: "",
		},
		{
			input: "Вот что у меня получилось: <img src=\"8882p0090sa2010q1482g4g539b7rmgz157qa1tx9re76na8816q8p8a9rc7" +
				"j1rx80ej0p0b0x474q2ebrfq88dct8wky001355jy30f0ge0q9y85n4qcnrb00c741jm1h7j41a3ax07y12mah4qy0t3a8dqrmrtb5" +
				"728mgdas608gtrz8\" fuse=\"true\"/>",
			result: "8882p0090sa2010q1482g4g539b7rmgz157qa1tx9re76na8816q8p8a9rc7j1rx80ej0p0b0x474q2ebrfq88dct8wky00135" +
				"5jy30f0ge0q9y85n4qcnrb00c741jm1h7j41a3ax07y12mah4qy0t3a8dqrmrtb5728mgdas608gtrz8",
		},
		{
			input: "Вот что у меня получилось: <img src=\"8882p0090sa2010q1482g4g539b7rmgz157qa1tx9re76na8816q8p8a9rc7" +
				"j1rx80ej0p0b0x474q2ebrfq88dct8wky001355jy30f0ge0q9y85n4qcnrb00c741jm1h7j41a3ax07y12mah4qy0t3a8dqrmrtb5" +
				"728mgdas608gtrz8\" fuse=\"true\">",
			result: "8882p0090sa2010q1482g4g539b7rmgz157qa1tx9re76na8816q8p8a9rc7j1rx80ej0p0b0x474q2ebrfq88dct8wky00135" +
				"5jy30f0ge0q9y85n4qcnrb00c741jm1h7j41a3ax07y12mah4qy0t3a8dqrmrtb5728mgdas608gtrz8",
		},
	}

	h := NewGigaChat(nil, nil, nil)

	for _, testCase := range cases {
		res, err := h.findImageID(testCase.input)
		require.Equal(t, testCase.err, err)
		require.Equal(t, testCase.result, res)
	}
}
