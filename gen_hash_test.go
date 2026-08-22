package main

import (
	"fmt"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestName(t *testing.T) {
	pwd := []byte("123456")
	hash, err := bcrypt.GenerateFromPassword(pwd, bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(hash))
}
