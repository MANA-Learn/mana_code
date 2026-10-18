package git

import (
	"errors"
	"strings"
)

func (r *Repo) CheckBranchName(name string) error {
	if strings.TrimSpace(name) != name || name == "" || strings.HasPrefix(name, "-") {
		return errors.New("invalid branch name")
	}
	_, e := r.run(nil, "check-ref-format", "--branch", name)
	return e
}

func (r *Repo) HasUpstream() (bool, error) {
	_, branch, e := r.HeadAndBranch()
	if e != nil || branch == "" {
		return false, e
	}
	return r.hasUpstreamFor(branch)
}

func (r *Repo) hasUpstreamFor(branch string) (bool, error) {
	value, e := r.run(nil, "config", "--get", "branch."+branch+".remote")
	if e != nil {
		// A missing configuration value has exit status 1; transport and process
		// errors must not silently turn into a new upstream push.
		var ge *Error
		if errors.As(e, &ge) {
			var exit interface{ ExitCode() int }
			if errors.As(ge.Err, &exit) && exit.ExitCode() == 1 {
				return false, nil
			}
		}
		return false, e
	}
	return strings.TrimSpace(string(value)) != "", nil
}
