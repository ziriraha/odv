package cmd

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/ziriraha/odv/lib"
	"github.com/ziriraha/odv/views"
)

func performSwitch(repoIndex int, repo *lib.Repository, state *views.RepoOperationState, targetBranch string) tea.Cmd {
	return func() tea.Msg {
		startTime := time.Now()

		if state.Name == ".workspace" {
			err := repo.AutoCommit(fmt.Sprintf("Before switching to '%s'", targetBranch))
			if err != nil {
				return views.RepoOperationDoneMsg{
					RepoIndex: repoIndex,
					Err:       fmt.Errorf("auto-commit failed before switch: %w", err),
					Duration:  time.Since(startTime),
				}
			}
		}

		return views.RepoOperationDoneMsg{
			RepoIndex: repoIndex,
			Err:       repo.SwitchBranch(targetBranch),
			Duration:  time.Since(startTime),
		}
	}
}

var switchExclude []string

var switchCmd = &cobra.Command{
	Use:   "switch [branch]",
	Short: "Switch to an existing branch.",
	Long:  "If a branch is specified, switch to it directly. If no branch is specified, displays a list to choose from.",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var selectedBranch string
		branches := lib.GetAllBranches()
		if len(branches) == 0 {
			cmd.Println("No branches found.")
			os.Exit(1)
		}

		if len(args) == 0 {
			choice, err := views.BranchSelectListView{
				Title:    "Select a branch to switch to",
				Branches: branches,
			}.Run()

			if err != nil {
				cmd.PrintErrf("Error running program: %v\n", err)
				os.Exit(1)
			}
			if choice == "" {
				return
			}
			selectedBranch = choice
		} else {
			selectedBranch, _ = strings.CutPrefix(args[0], "odoo-dev:")
		}

		if !slices.Contains(branches, selectedBranch) {
			cmd.PrintErrf("branch '%s' was not found\n", selectedBranch)
			os.Exit(1)
		}
		version := lib.DetectVersion(selectedBranch)

		repoBranches := make(map[string]string)
		for repoName, repository := range lib.GetRepositories() {
			if slices.Contains(switchExclude, repoName) {
				continue
			}
			branchName := selectedBranch
			if !repository.BranchExists(branchName) {
				if repoName == ".workspace" {
					if err := repository.CreateBranchFrom("main", branchName); err != nil {
						cmd.PrintErrf("failed to create branch for .workspace: %v", err)
					}
				} else {
					branchName = version
					if !repository.BranchExists(branchName) {
						branchName = lib.FallbackBranch
						if !repository.BranchExists(branchName) {
							cmd.PrintErrf("no suitable branch found for '%s' in repo '%s' (tried: %s, %s, %s)\n", selectedBranch, repoName, selectedBranch, version, lib.FallbackBranch)
							os.Exit(1)
						}
					}
				}
			}
			repoBranches[repoName] = branchName
		}

		skipped := make(map[int]bool)
		states := make([]*views.RepoOperationState, len(lib.GetSortedRepoNames()))
		targetBranches := make([]string, len(lib.GetSortedRepoNames()))
		for i, repoName := range lib.GetSortedRepoNames() {
			s := views.NewRepoOperationState(repoName)
			states[i] = &s
			if slices.Contains(switchExclude, repoName) {
				skipped[i] = true
			} else {
				targetBranches[i] = repoBranches[repoName]
			}
		}

		failCount, err := views.RepoBranchSpinnerView{
			Title:          "Switching branches",
			States:         states,
			SkippedIndices: skipped,
			LaunchOp: func(i int) tea.Cmd {
				return performSwitch(i, lib.GetRepository(states[i].Name), states[i], targetBranches[i])
			},
			RenderRepo: func(i int, state *views.RepoOperationState) string {
				if skipped[i] {
					return fmt.Sprintf("%s %s - excluded\n",
						views.FaintStyle.Render("⊘"),
						views.RenderRepoName(state.Name))
				}
				tb := targetBranches[i]
				switch state.Status {
				case views.StatusInProgress:
					return state.RenderInProgress(fmt.Sprintf("switching to '%s'", tb))
				case views.StatusDone:
					return state.RenderDone(fmt.Sprintf("switched to '%s'", tb))
				case views.StatusFailed:
					return state.RenderFailed(fmt.Sprintf("failed to switch to '%s'", tb))
				}
				return ""
			},
		}.Run()

		if err != nil {
			cmd.PrintErrln(err)
			os.Exit(1)
		}
		if failCount > 0 {
			os.Exit(1)
		}
	},
}

func init() {
	switchCmd.Flags().StringSliceVarP(&switchExclude, "exclude", "e", nil, "Exclude repo(s) by name, comma-separated (e.g. --exclude enterprise,odoo).")
	rootCmd.AddCommand(switchCmd)
}
