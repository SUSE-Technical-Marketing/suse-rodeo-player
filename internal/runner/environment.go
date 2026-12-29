package runner

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
)

// starter is what runs a script, with the script's own command as its arguments:
// a bash script that prepares the environment and then becomes the script. It is
// a file, on the lab host as on another machine, so that no value shows in a process list.
//
// What comes later wins: the sandbox's ID, the machine's env_file, its environment,
// and last the player's own, on the lab host.
func (r *Runner) starter(e config.Environment, own map[string]string) string {
	var b strings.Builder
	export := func(all map[string]string) {
		for _, k := range slices.Sorted(maps.Keys(all)) {
			fmt.Fprintf(&b, "export %s=%s\n", k, machine.Quote(all[k]))
		}
	}
	export(map[string]string{"PATH": systemPath, "LANG": "C.UTF-8"})
	if r.cfg.SandboxID != "" {
		export(map[string]string{sandboxID: r.cfg.SandboxID})
	}
	if e.EnvFile != "" {
		file := machine.Quote(filepath.Clean(e.EnvFile))
		fmt.Fprintf(&b, "[ -r %s ] || { echo '[rodeo player] cannot read env_file' %s; exit 1; }\n"+
			"read_env() { set -a; . %s; set +a; }; read_env\n", file, file, file) // in a function, or it could replace "$@"
	}
	export(e.Variables)
	export(own)
	// Beside the commands is where fail-message leaves its mark.
	// Only a function can end the script that calls it.
	b.WriteString("fail-message() { command fail-message \"$@\"; exit 1; }; export -f fail-message\n")
	b.WriteString("export PATH=\"${RODEO_PLAYER_FAILED%/*}/bin:$PATH\"\nexec \"$@\"\n")
	return b.String()
}
