package main

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
	"github.com/spf13/viper"
	"gopkg.in/natefinch/lumberjack.v2"
)

func main() {
	// CONFIG
	viper.SetConfigFile(".env")
	viper.ReadInConfig()

	// LOGGING
	logRotator := &lumberjack.Logger{
		Filename:   viper.Get("LOG_FILE").(string),
		MaxSize:    50,
		MaxBackups: 3,
		MaxAge:     30,
		Compress:   true,
		LocalTime:  true,
	}
	log.SetOutput(logRotator)
	log.SetFlags(log.LstdFlags | log.Lshortfile | log.LUTC)

	// Traverse filesystem
	err := filepath.WalkDir(viper.Get("GIT_DIR").(string), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Println("Error walking the filesystem")
			os.Exit(1)
		}

		if d.IsDir() {
			repo, err := git.PlainOpen(path)
			if err != nil {
				return nil
			}

			log.Printf("==== Repository: %s ==== \n", path)
			refreshRepo(repo)

			return filepath.SkipDir
		}
		return nil
	})

	if err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func repoHasChanges(r *git.Repository) (bool, error) {
	worktree, err := r.Worktree()
	if err != nil {
		return false, err
	}

	status, err := worktree.Status()
	if err != nil {
		return false, err
	}

	if status.IsClean() {
		return false, nil
	} else {
		return true, nil
	}
}

func refreshRepo(r *git.Repository) error {
	worktree, err := r.Worktree()
	if err != nil {
		return err
	}

	hasChanges, err := repoHasChanges(r)

	if err != nil {
		return err
	}

	if hasChanges {
		log.Println("Repo has changes. Skipping...")
	} else {
		log.Println("Repo is clean. Refreshing...")

		publicKeys, err := ssh.NewPublicKeysFromFile("git", viper.Get("PUB_KEY_PATH").(string), "")
		if err != nil {
			return err
		}

		err = worktree.Pull(&git.PullOptions{
			RemoteName: "origin",
			Progress:   os.Stdout,
			Auth:       publicKeys,
		})

		if err != nil {
			if err == git.NoErrAlreadyUpToDate {
				log.Println("Repo is already up to date.")
				return nil
			}
			log.Fatalf("Pull failed: %v", err)
			return err
		}
	}

	head, err := r.Head()
	if err != nil {
		return err
	}

	log.Printf("Successfully updated repo %s", head.Name().Short())
	return nil
}
