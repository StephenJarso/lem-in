// alfonce responsibilty
/*READ file
*/
package parser

import (
	"os"
	"bufio"
	"errors"
	"fmt"
    "strconv"
	"strings"
)

//get txt file name
func GetFiles(args []string) (string, error) {
if len(args) != 1 {
	return "", errors.New("Invalid input")
}

arg := args[0]
	if !strings.HasSuffix(arg, ".txt") {
		return "", errors.New("Input file must end with .txt")
	}

	return arg, nil
}

