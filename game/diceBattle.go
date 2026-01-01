package game

import (
	"fmt"
	"math/rand"
	"time"
)

func DiceBattle() {
	length := 5
	computerScore := 0
	userScore := 0
	draw := 0
	for i := 0; i < length; i++ {
		fmt.Println("<DICE BATTLE>")
		fmt.Println("1.Roll Dice")
		fmt.Println("0.EXIT..")
		var player int
		fmt.Println("Enter your choice:")
		fmt.Scan(&player)

		switch player {
		case 1:
			rand.Seed(time.Now().UnixNano())
			computer := rand.Intn(6) + 1
			fmt.Println("Computer :", computer)
			user := rand.Intn(6) + 1
			fmt.Println("Player :", user)
			if computer > user {

				computerScore++
			} else if computer == user {
				draw++
			} else {

				userScore++
			}
		case 0:
			fmt.Println("Exit...")
			return
		default:
			fmt.Println("Invalid choice.")
		}

	}
	if userScore > computerScore {
		fmt.Println("YOU WIN..")
	} else if computerScore > userScore {
		fmt.Println("YOU LOOSE.!")
	} else {
		fmt.Println("It's a DRAW.")
	}
	fmt.Println("Player Score:", userScore)
	fmt.Println("Computer Score:", computerScore)
	fmt.Println("Draw:", draw)
}
