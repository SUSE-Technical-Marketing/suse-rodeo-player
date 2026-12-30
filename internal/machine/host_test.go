package machine

import (
	"strings"
	"testing"
)

func TestOutside(t *testing.T) {
	got := strings.Join(Outside([]string{"--wait"}, "sh", "-c", "echo $1 ${2#x}"), "|")
	if got != "systemd-run|--quiet|--collect|--wait|--|sh|-c|echo $$1 $${2#x}" {
		t.Error(got)
	}
}
