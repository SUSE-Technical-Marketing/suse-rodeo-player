// Package account gives up root for the student's account.
package account

import (
	"errors"
	"os"
	"os/user"
	"strconv"
	"syscall"
)

var errRoot = errors.New("the student's terminal and files must not run as root")

// Become gives up root for the account named, for good. With no name it only
// makes sure that this is not root.
func Become(name string) error {
	if name == "" {
		if os.Geteuid() == 0 {
			return errRoot
		}
		return nil
	}
	account, err := user.Lookup(name)
	if err != nil {
		return err
	}
	uid, uidErr := strconv.Atoi(account.Uid)
	gid, gidErr := strconv.Atoi(account.Gid)
	names, groupErr := account.GroupIds()
	if err := errors.Join(uidErr, gidErr, groupErr); err != nil {
		return err
	}
	if uid == 0 {
		return errRoot
	}
	groups := make([]int, len(names))
	for i, g := range names {
		if groups[i], err = strconv.Atoi(g); err != nil {
			return err
		}
	}
	return errors.Join(
		syscall.Setgroups(groups), syscall.Setgid(gid), syscall.Setuid(uid),
		os.Setenv("HOME", account.HomeDir), os.Setenv("USER", name), os.Setenv("LOGNAME", name), os.Chdir("/"),
	)
}
