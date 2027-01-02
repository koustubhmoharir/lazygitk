package git_commands

import "fmt"

// Fork: the refusals that git bisect start makes for its terms, checked before it runs, so
// that the question for the terms can ask again. Git writes BISECT_START before it checks
// the terms, so a refused start leaves a bisect behind, and the caller must reset it.
// The names are the commands of git bisect, which Git 2.51 refuses as terms. A Git that
// refuses more still refuses them in start, and Git's own message is then shown.
var bisectCommandNames = []string{"help", "log", "next", "replay", "reset", "run", "skip", "start", "terms", "view", "visualize"}

// CheckOldTerm returns why git bisect refuses oldTerm for the commits that are old, or nil.
// It does not start a bisect.
func (self *BisectCommands) CheckOldTerm(oldTerm string) error {
	if err := self.checkTerm(oldTerm); err != nil {
		return err
	}
	return checkTermMeaning(oldTerm, "bad", "new")
}

// CheckTerms returns why git bisect refuses the pair of terms, or nil. It does not start a
// bisect.
func (self *BisectCommands) CheckTerms(oldTerm string, newTerm string) error {
	if err := self.checkTerm(oldTerm); err != nil {
		return err
	}
	if err := self.checkTerm(newTerm); err != nil {
		return err
	}
	if oldTerm == newTerm {
		return fmt.Errorf("please use two different terms")
	}
	if err := checkTermMeaning(oldTerm, "bad", "new"); err != nil {
		return err
	}
	return checkTermMeaning(newTerm, "good", "old")
}

// checkTerm applies the rules for every term: it is a valid ref name under refs/bisect/, and it
// is not the name of a command.
func (self *BisectCommands) checkTerm(term string) error {
	cmdArgs := NewGitCmd("check-ref-format").Arg("refs/bisect/" + term).ToArgv()
	if err := self.cmd.New(cmdArgs).DontLog().Run(); err != nil {
		return fmt.Errorf("'%s' is not a valid term", term)
	}
	for _, name := range bisectCommandNames {
		if term == name {
			return fmt.Errorf("can't use the builtin command '%s' as a term", term)
		}
	}
	return nil
}

// checkTermMeaning refuses term when it is one of the words that Git gives the other side's
// meaning: "bad" and "new" cannot be the term for old commits, "good" and "old" not the term for
// new ones.
func checkTermMeaning(term string, refused ...string) error {
	for _, name := range refused {
		if term == name {
			return fmt.Errorf("can't change the meaning of the term '%s'", term)
		}
	}
	return nil
}
