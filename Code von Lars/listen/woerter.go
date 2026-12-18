package listen

import "fmt"

func WoerterGross(s string) string {

	result := ""

	for i, el := range s {

		if el == ' ' {
			return fmt.Sprintf("%d", i)
		}

	}
	return result
}
