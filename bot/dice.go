package bot

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
)

func CallbackRoll(arguments []string, user string) string {
	if len(arguments) == 1 {
		d20 := rand.Intn(20) + 1
		response := fmt.Sprintf("<@%s> You roll a %s on a 20 sided die.", user, strconv.Itoa(d20))
		return response
	}
	re := regexp.MustCompile(`^(\d{0,4})[Dd](\d{1,4})$`)
	matches := re.FindStringSubmatch(arguments[1])
	if len(matches) != 3 {
		response := fmt.Sprintf("<@%s> Invalid dice roll format: %s", user, arguments[1])
		return response
	}

	countStr := matches[1]
	sidesStr := matches[2]

	count := 1
	if countStr != "" {
		count, _ = strconv.Atoi(countStr)
	}

	sides, _ := strconv.Atoi(sidesStr)

	total := 0
	for i := 0; i < count; i++ {
		roll := rand.Intn(sides) + 1
		total += roll
	}

	return fmt.Sprintf("<@%s> You roll %sd%s for a total of %s", user, strconv.Itoa(count), sidesStr, strconv.Itoa(total))
}