package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func generatePassword() {
	password := "admin123"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		fmt.Println("Erreur:", err)
		return
	}
	fmt.Println(string(hash))
}
