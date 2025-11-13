// Gosh is a minimalistic shell for UNIX(-like) operating systems
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		// Shell Prompt
		fmt.Print("gosh/> ")

		// Read the keyboard input
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}

		// Handle the execution of command
		if err := execInput(input); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}

}

func execInput(input string) error {
	// Remove leading/trailing spaces
	input = strings.TrimSpace(input)

	// Remove the newline character at the end
	input = strings.TrimSuffix(input, "\n")

	// Split the input at each space to separate the command and args
	args := strings.Split(input, " ")

	// Check for built-in commands
	switch args[0] {
	case "cd":
		// 'cd' to home dir with empty space path not yet supported
		if len(args) < 2 {
			return errors.New("path required")
		}

		// Change directory and return error
		return os.Chdir(args[1])

	case "exit":
		os.Exit(0)
	}

	// Prepare the command to execute
	cmd := exec.Command(args[0], args[1:]...)

	// Set the correct output devices
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	// Execute the command and return the error
	return cmd.Run()
}
