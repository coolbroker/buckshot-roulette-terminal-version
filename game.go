package main

import (
	"fmt"
	"os"
	"time"
)

type Game struct {
	playerHealth int
	dealerHealth int
	round        int
	dealerMove   bool
	weapon       Weapon
}

func (g *Game) Run() {
	g.playerHealth = 4
	g.dealerHealth = 4
	g.round = 1
	g.dealerMove = false
	g.weapon = Weapon{}

	clearConsole()

	for {
		g.weapon.Load(g.round == 1)
		for len(g.weapon.bullets) > 0 {
			if g.dealerMove {
				clearConsole()

				g.dealerTurn()
			} else {
				clearConsole()

				g.playerTurn()
			}
			g.checkGameOver()
		}
		g.round++
	}
}

func (g *Game) checkGameOver() {
	if g.playerHealth == 0 {
		delayDisplay("[ВЫ МЕРТВЫ.]", gameLogDisplaySpeed)

		os.Exit(0)
	} else if g.dealerHealth == 0 {
		delayDisplay("[ДИЛЕР МЕРТВ.]", gameLogDisplaySpeed)

		os.Exit(0)
	}
}

func (g *Game) dealerTurn() {
	delayDisplay(fmt.Sprintf("%15s %d\n\n", "[РАУНД]", g.round), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s\n\n", "[Ход дилера...]"), menuDisplaySpeed)

	time.Sleep(dealerTurn)

	lives, blanks := g.weapon.GetLivesAndBlanks()

	if blanks >= lives || lives == 0 {
		if g.weapon.Shot() == liveBullet {
			delayDisplay("Дилер выстрелил в себя! ", gameLogDisplaySpeed)
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Дилер -1 жизнь.\n\n", gameLogDisplaySpeed)

			g.dealerHealth--
			g.dealerMove = false

			time.Sleep(gameLogDisplaySpeed)
		} else {
			delayDisplay("Дилер выстрелил в себя! ", gameLogDisplaySpeed)
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)

			time.Sleep(gameLogDisplaySpeed)
		}
	} else {
		g.dealerMove = false

		if g.weapon.Shot() == liveBullet {
			fmt.Print("Дилер выстрелил в вас! ")
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Игрок -1 жизнь.\n\n", gameLogDisplaySpeed)

			g.playerHealth--
		} else {
			fmt.Print("Дилер выстрелил в вас! ")
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)

			time.Sleep(gameLogDisplaySpeed)
		}
	}
}

func (g *Game) playerTurn() {
	lives, blanks := g.weapon.GetLivesAndBlanks()

	delayDisplay(fmt.Sprintf("%15s %d\n\n", "[РАУНД]", g.round), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s\n\n", "[Ваш ход...]"), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s %d\n", "[ВАШИ ЖИЗНИ]", g.playerHealth), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s %d", "[ЖИЗНИ ДИЛЕРА]", g.dealerHealth), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("\n\n%15s %d", "[БОЕВЫХ]", lives), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("\n%15s %d", "[ХОЛОСТЫХ]", blanks), menuDisplaySpeed)
	delayDisplay("\n\n  1. [ВЫСТРЕЛ В СЕБЯ]", menuDisplaySpeed)
	delayDisplay("\n  2. [ВЫСТРЕЛ В ДИЛЕРА]", menuDisplaySpeed)
	delayDisplay("\n\n     [ВЫБОР...] ", menuDisplaySpeed)

	var choice int

	for {
		input, err := intInput()
		if err != nil {
			fmt.Print("     [ВЫБОР...] ")
			continue
		}

		choice = input
		break
	}

	switch choice {
	case 1:
		if g.weapon.Shot() == liveBullet {
			fmt.Printf("\nВы выстрелили в себя! ")
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			fmt.Print("Игрок -1 жизнь.\n\n")

			g.playerHealth--
			g.dealerMove = true

			time.Sleep(gameLogDisplaySpeed)

		} else {
			fmt.Printf("\nВы выстрелили в себя! ")
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)

			time.Sleep(gameLogDisplaySpeed)
		}
	case 2:
		g.dealerMove = true

		if g.weapon.Shot() == liveBullet {
			fmt.Printf("\nВы выстрелили в дилера! ")
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Дилер -1 жизнь.\n\n", gameLogDisplaySpeed)

			g.dealerHealth--

			time.Sleep(gameLogDisplaySpeed)
		} else {
			fmt.Printf("\nВы выстрелили в дилера! ")
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)

			time.Sleep(gameLogDisplaySpeed)
		}
	}
}
