package initcmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"github.com/lucasnevespereira/resb/examples"
)

var initCmd = &cobra.Command{
	Use:   "init [file]",
	Short: "Writes a sample resume to start from (default resume.json)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "resume.json"
		if len(args) == 1 {
			path = args[0]
		}
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%s already exists", path)
		}
		if err != nil {
			return err
		}
		if _, err := f.Write(examples.Resume); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		fmt.Printf("Wrote %s. Edit it, then run: resb -f %s\n", path, path)
		return nil
	},
}

func Cmd() *cobra.Command {
	return initCmd
}
