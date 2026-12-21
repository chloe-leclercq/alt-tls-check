package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	sc := bufio.NewScanner(os.Stdin)
	count := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && len(line) < 89 { count++ }
	}
	fmt.Printf("cidr_blocks=%d\n", count)
}