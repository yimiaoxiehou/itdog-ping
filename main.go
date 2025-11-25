package main

import (
	"fmt"
)

func main() {
	taskID := "20251125112353mdnruaak98xglrty89"
	tok := GenerateToken(taskID)
	fmt.Println(tok) // 输出：650091754ab7071c
}
