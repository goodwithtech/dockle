package report

import (
	"fmt"
	"io"

	"github.com/goodwithtech/dockle/config"

	"github.com/goodwithtech/dockle/pkg/color"
	"github.com/goodwithtech/dockle/pkg/types"
)

const (
	LISTMARK = "*"
	COLON    = ":"
	SPACE    = " "
	TAB      = "	"
	NEWLINE  = "\n"
)

var AlertLevelColors = map[int]color.Color{
	types.InfoLevel:   color.Magenta,
	types.WarnLevel:   color.Yellow,
	types.FatalLevel:  color.Red,
	types.PassLevel:   color.Green,
	types.SkipLevel:   color.Blue,
	types.IgnoreLevel: color.Blue,
}

type ListWriter struct {
	Output io.Writer
	NoColor bool
}

func (lw ListWriter) Write(assessMap types.AssessmentMap) (abend bool, err error) {
	codeOrderLevel := getCodeOrder()
	for _, ass := range codeOrderLevel {
		if _, ok := assessMap[ass.Code]; !ok {
			continue
		}
		assess := assessMap[ass.Code]
		if err := lw.showTargetResult(assess.Code, assess.Level, assess.Assessments); err != nil {
			return false, err
		}
		if assess.Level >= config.Conf.ExitLevel {
			abend = true
		}
	}
	return abend, nil
}

func (lw ListWriter) showTargetResult(code string, level int, assessments []*types.Assessment) error {
	if err := lw.showTitleLine(code, level); err != nil {
		return err
	}
	if level > types.IgnoreLevel {
		for _, assessment := range assessments {
			if err := lw.showDescription(assessment); err != nil {
				return err
			}
		}
	}
	return nil
}

func (lw ListWriter) showTitleLine(code string, level int) error {
	if lw.NoColor {
		_, err := fmt.Fprint(lw.Output, AlertLabels[level], TAB, "-", SPACE, code, COLON, SPACE, types.TitleMap[code], NEWLINE)
		return err
	}
	cyan := color.Cyan
	_, err := fmt.Fprint(lw.Output, colorizeAlert(level), TAB, "-", SPACE, cyan.Add(code), COLON, SPACE, types.TitleMap[code], NEWLINE)
	return err
}

func (lw ListWriter) showDescription(assessment *types.Assessment) error {
	_, err := fmt.Fprint(lw.Output, TAB, LISTMARK, SPACE, assessment.Desc, NEWLINE)
	return err
}

func colorizeAlert(alertLevel int) string {
	return AlertLevelColors[alertLevel].Add(AlertLabels[alertLevel])
}
