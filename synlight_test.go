package synlight

import (
	"io/ioutil"
	"os"
	"strings"
	"testing"
)

func TestLighter(t *testing.T) {
	hl := New(Options{Format: HTML})
	data, _ := ioutil.ReadFile("synlight.go")
	hl.Highlight(data, "go", os.Stdout)
}
