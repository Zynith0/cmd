package cmd

import (
	"fmt"
	"log"
	"os/exec"
)

func Command(name string, arg ...string) {
	cmd, err := exec.Command(name, arg...).Output()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(cmd))
}
