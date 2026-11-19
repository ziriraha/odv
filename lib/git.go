package lib

import (
	"fmt"
	"slices"
	"strings"
	"sync"
)

const (
	RemoteOrigin   = "origin"
	RemoteDev      = "dev"
	FallbackBranch = "master"
)

type Repository struct {
	lock            sync.RWMutex
	getBranchesOnce sync.Once
	path            string
	Color           func(format string, a ...any) string
	branches        []string
}

func (r *Repository) readCommand(args ...string) (string, error) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	return runCommand("git", append([]string{"-C", r.path}, args...)...)
}

func (r *Repository) writeCommand(args ...string) error {
	r.lock.Lock()
	defer r.lock.Unlock()
	_, err := runCommand("git", append([]string{"-C", r.path}, args...)...)
	return err
}

func (r *Repository) GetBranches() []string {
	r.getBranchesOnce.Do(func() {
		output, err := r.readCommand("branch")
		if err == nil {
			for line := range strings.SplitSeq(output, "\n") {
				line = strings.TrimSpace(line)
				line = strings.TrimPrefix(line, "* ")
				if line != "" {
					r.branches = append(r.branches, line)
				}
			}
		}
	})
	return slices.Clone(r.branches)
}

func (r *Repository) BranchExists(branchName string) bool {
	return slices.Contains(r.GetBranches(), branchName)
}

func (r *Repository) SwitchBranch(branchName string) error {
	return r.writeCommand("switch", branchName)
}

func (r *Repository) CreateBranchFrom(baseBranch, newBranch string) error {
	err := r.writeCommand("branch", newBranch, baseBranch)
	if err == nil {
		r.getBranchesOnce = sync.Once{} // reset so branches will be reloaded on next GetBranches call
	}
	return err
}

func (r *Repository) DeleteBranch(branchName string) error {
	err := r.writeCommand("branch", "-D", branchName)
	if err == nil {
		r.getBranchesOnce = sync.Once{} // reset so branches will be reloaded on next GetBranches call
	}
	return err
}

func (r *Repository) GetCurrentBranch() string {
	output, err := r.readCommand("branch", "--show-current")
	if err != nil {
		panic(fmt.Errorf("GetCurrentBranch error: %v", err))
	}
	return strings.TrimSpace(output)
}

func (r *Repository) GetStatus() ([]string, error) {
	output, err := r.readCommand("status", "--porcelain=v2")
	if err != nil {
		return nil, err
	}
	return parseStatus(output)
}

func parseStatus(output string) ([]string, error) {
	var changes []string
	for line := range strings.SplitSeq(output, "\n") {
		if line == "" || strings.HasPrefix(line, "# ") {
			continue
		}
		var fieldCount int
		switch line[0] {
		case '1':
			fieldCount = 9
		case '2':
			fieldCount = 10
		case 'u':
			fieldCount = 11
		case '?', '!':
			if len(line) < 3 || line[1] != ' ' {
				return nil, fmt.Errorf("invalid status record: %q", line)
			}
			changes = append(changes, strings.Repeat(line[:1], 2)+" "+line[2:])
			continue
		default:
			continue // Ignore future record types.
		}
		fields := strings.SplitN(line, " ", fieldCount)
		if len(fields) != fieldCount || len(fields[1]) != 2 {
			return nil, fmt.Errorf("invalid status record: %q", line)
		}
		path := fields[fieldCount-1]
		if line[0] == '2' {
			destination, source, ok := strings.Cut(path, "\t")
			if !ok {
				return nil, fmt.Errorf("invalid rename/copy status record: %q", line)
			}
			path = source + " -> " + destination
		}
		changes = append(changes, strings.ReplaceAll(fields[1], ".", " ")+" "+path)
	}
	return changes, nil
}

type RepositoryStatus struct {
	Branch  string
	Ahead   int
	Behind  int
	Changes []string
}

func (r *Repository) GetBranchStatus() (RepositoryStatus, error) {
	output, err := r.readCommand("status", "--porcelain=v2", "--branch", "--ahead-behind")
	if err != nil {
		return RepositoryStatus{}, err
	}
	return parseBranchStatus(output)
}

func parseBranchStatus(output string) (RepositoryStatus, error) {
	status := RepositoryStatus{Ahead: -1, Behind: -1}
	var err error
	status.Changes, err = parseStatus(output)
	if err != nil {
		return status, err
	}
	for line := range strings.SplitSeq(output, "\n") {
		if branch, ok := strings.CutPrefix(line, "# branch.head "); ok {
			status.Branch = branch
		} else if counts, ok := strings.CutPrefix(line, "# branch.ab "); ok {
			if n, err := fmt.Sscanf(counts, "+%d -%d", &status.Ahead, &status.Behind); err != nil || n != 2 {
				return status, fmt.Errorf("invalid ahead/behind status record: %q", line)
			}
		}
	}
	return status, nil
}

func (r *Repository) PullRebase(remote, branch string) error {
	return r.writeCommand("pull", "--rebase", remote, branch)
}

func (r *Repository) FetchRefspec(remote, branch string) error {
	return r.writeCommand("fetch", remote, fmt.Sprintf("%s:%s", branch, branch))
}

func (r *Repository) Push(remote, branch string, forceWithLease bool) error {
	args := []string{"push", remote, branch}
	if forceWithLease {
		args = append(args, "--force-with-lease")
	}
	return r.writeCommand(args...)
}

func (r *Repository) CommitAll(message string) error {
	if err := r.writeCommand("add", "--all"); err != nil {
		return err
	}
	return r.writeCommand("commit", "-m", message)
}
