package main

import (
	"fmt"

	"github.com/google/uuid"
)

func main() {
	id := uuid.NewSHA1(uuid.NameSpaceDNS, []byte("unikraft.org"))
	fmt.Printf("Hello, Unikraft! UUID: %s\n", id.String())
}
