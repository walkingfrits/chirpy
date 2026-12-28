package main

import "strings"

func profanityFilter(body string) string {
	swearwords := []string{"kerfuffle", "sharbert", "fornax"}
	bodyMap := strings.Split(body, " ")
	for _, word := range swearwords {
		for i, w := range bodyMap {
			if strings.ToLower(w) == word {
				bodyMap[i] = "****"
			}
		}
	}
	return strings.Join(bodyMap, " ")
}
