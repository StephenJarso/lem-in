// alfonce responsibilty
/*READ file
 */
package parser

import (
	"bufio"
	"errors"
	"fmt"
	"lem-in/internal/domain"
	"os"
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

//determine start and end

func FillNest(filename string) (*domain.Graph,error) {

}

