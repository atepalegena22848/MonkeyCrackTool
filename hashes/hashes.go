package hashes

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
)

func CheckPassword(hash string, word string, hash_type string) {
	switch hash_type {
	case "sha256":
		sum := sha256.Sum256([]byte(word))
		calc_hash := fmt.Sprintf("%x", sum)
		if calc_hash == hash {
			fmt.Printf("hash: %s\ntext: %s\n", hash, word)
		}
	case "md5":
		sum := md5.Sum([]byte(word))
		calc_hash := fmt.Sprintf("%x", sum)
		if calc_hash == hash {
			fmt.Printf("hash: %s\ntext: %s\n", hash, word)
		}
	case "sha1":
		sum := sha1.Sum([]byte(word))
		calc_hash := fmt.Sprintf("%x", sum)
		if calc_hash == hash {
			fmt.Printf("hash: %s\ntext: %s\n", hash, word)
		}
	case "sha512":
		sum := sha512.Sum512([]byte(word))
		calc_hash := fmt.Sprintf("%x", sum)
		if calc_hash == hash {
			fmt.Printf("hash: %s\ntext: %s\n", hash, word)
		}
	}
}
