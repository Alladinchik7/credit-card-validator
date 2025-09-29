package usrinput

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func GetUserInput() (string, error) {
	buf := bufio.NewReader(os.Stdin)
	fmt.Print("Enter: ")
	rd, err := buf.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed read to input")
	}
	rd = strings.TrimSpace(rd)

	return handleStr(rd), nil
}

func handleStr(usrStr string) string {
	arrStr := strings.Fields(usrStr)

	return strings.Join(arrStr, "")
}