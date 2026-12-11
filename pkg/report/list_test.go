package report

import (
	"errors"
	"testing"

	"github.com/goodwithtech/dockle/pkg/types"
)

type failingListOutput struct {
	writesBeforeFailure int
	err                 error
}

func (w *failingListOutput) Write(p []byte) (int, error) {
	if w.writesBeforeFailure == 0 {
		return 0, w.err
	}
	w.writesBeforeFailure--
	return len(p), nil
}

func TestListWriter_WriteError(t *testing.T) {
	wantErr := errors.New("output unavailable")
	assessments := types.CreateAssessmentMap(types.AssessmentSlice{
		{Code: types.AvoidLatestTag, Desc: "Avoid 'latest' tag"},
	}, nil, false)

	tests := []struct {
		name                string
		noColor             bool
		writesBeforeFailure int
	}{
		{name: "colored title"},
		{name: "plain title", noColor: true},
		{name: "description", writesBeforeFailure: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := ListWriter{
				Output:  &failingListOutput{writesBeforeFailure: tt.writesBeforeFailure, err: wantErr},
				NoColor: tt.noColor,
			}
			if _, err := writer.Write(assessments); !errors.Is(err, wantErr) {
				t.Errorf("Write error = %v, want %v", err, wantErr)
			}
		})
	}
}
