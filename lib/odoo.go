package lib

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	versionPrefixPattern = regexp.MustCompile(`^(master|(?:saas-)?[0-9]+\.[0-9]+)(?:-|$)`)
	versionBranchPattern = regexp.MustCompile(`^(master|(?:saas-)?[0-9]+\.[0-9]+)$`)
)

// GetVersion returns the base version branch, defaulting to master for unrecognized names.
func GetVersion(branch string) string {
	if match := versionPrefixPattern.FindStringSubmatch(branch); match != nil {
		return match[1]
	}
	return FallbackBranch
}

func IsVersionBranch(branch string) bool {
	return versionBranchPattern.MatchString(branch)
}

func GetRemoteForBranch(branch string) string {
	if !IsVersionBranch(branch) {
		return RemoteDev
	}
	return RemoteOrigin
}

func SortBranches(branches []string) {
	slices.SortFunc(branches, func(a, b string) int {
		aVersion := strings.TrimPrefix(GetVersion(a), "saas-")
		bVersion := strings.TrimPrefix(GetVersion(b), "saas-")
		comparison := strings.Compare(aVersion, bVersion)
		if comparison != 0 {
			return -comparison
		}
		return strings.Compare(a, b)
	})
}

func (r *Repository) AutoCommit(message string) error {
	changes, err := r.GetStatus()
	if err == nil && len(changes) > 0 {
		commitMessage := fmt.Sprintf("odv auto-commit %v\n\n%s", time.Now().Format(time.RFC3339), message)
		return r.CommitAll(commitMessage)
	}
	return err
}
