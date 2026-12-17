package main

import (
	"errors"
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

	for {
		g.weapon.Load(g.round == 1)

		for len(g.weapon.bullets) > 0 {
			clearConsole()
			delayDisplay(fmt.Sprintf("%15s %d\n\n", "[РАУНД]", g.round), menuDisplaySpeed)

			if g.dealerMove {
				g.dealerTurn()
			} else {
				g.showUI()

				for {
					choice, err := g.getChoice()
					if err != nil {
						fmt.Printf("     error: %v\n", err)
						continue
					}
					err = g.playerTurn(choice)
					if err != nil {
						fmt.Printf("     error: %v\n", err)
						continue
					}
					break
				}
			}

			g.checkGameOver()
		}
		g.round++
		g.dealerMove = false
	}
}

func (g *Game) checkGameOver() {
	if g.playerHealth == 0 {
		delayDisplay("[ВЫ МЕРТВЫ.]", gameLogDisplaySpeed)
	} else if g.dealerHealth == 0 {
		delayDisplay("[ДИЛЕР МЕРТВ.]", gameLogDisplaySpeed)
	}

	if g.dealerHealth == 0 || g.playerHealth == 0 {
		os.Exit(0)
	}
}

func (g *Game) dealerTurn() {
	delayDisplay(fmt.Sprintf("%15s\n\n", "[Ход дилера...]"), menuDisplaySpeed)

	time.Sleep(dealerTurn)

	lives, blanks := g.weapon.GetLivesAndBlanks()

	if blanks >= lives || lives == 0 {
		delayDisplay("Дилер выстрелил в себя! ", gameLogDisplaySpeed)

		bullet := g.weapon.Shot()

		switch bullet {
		case Live:
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Дилер -1 жизнь.\n\n", gameLogDisplaySpeed)

			g.dealerHealth--
			g.dealerMove = false
		case Blank:
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)
		}
	} else {
		delayDisplay("Дилер выстрелил в вас! ", gameLogDisplaySpeed)

		bullet := g.weapon.Shot()

		switch bullet {
		case Live:
			g.playerHealth--

			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Игрок -1 жизнь.\n\n", gameLogDisplaySpeed)
		case Blank:
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)
		}

		g.dealerMove = false
	}

	time.Sleep(gameLogDisplaySpeed)
}

func (g *Game) showUI() {
	lives, blanks := g.weapon.GetLivesAndBlanks()

	delayDisplay(fmt.Sprintf("%15s\n\n", "[Ваш ход...]"), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s %d\n", "[ВАШИ ЖИЗНИ]", g.playerHealth), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("%15s %d", "[ЖИЗНИ ДИЛЕРА]", g.dealerHealth), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("\n\n%15s %d", "[БОЕВЫХ]", lives), menuDisplaySpeed)
	delayDisplay(fmt.Sprintf("\n%15s %d", "[ХОЛОСТЫХ]", blanks), menuDisplaySpeed)
	delayDisplay("\n\n  1. [ВЫСТРЕЛ В СЕБЯ]", menuDisplaySpeed)
	delayDisplay("\n  2. [ВЫСТРЕЛ В ДИЛЕРА]", menuDisplaySpeed)
	delayDisplay("\n  _. [ИСПОЛЬЗОВАТЬ ПРЕДМЕТ] [SOON]\n", menuDisplaySpeed)
}

func (g *Game) getChoice() (int, error) {
	delayDisplay("\n     [ВЫБОР...] ", menuDisplaySpeed)

	input, err := intInput()

	return input, err
}

func (g *Game) playerTurn(choice int) error {
	switch choice {
	case 1:
		fmt.Printf("\nВы выстрелили в себя! ")

		bullet := g.weapon.Shot()

		switch bullet {
		case Live:
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			fmt.Print("Игрок -1 жизнь.\n\n")

			g.playerHealth--
			g.dealerMove = true
		case Blank:
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)
		}
	case 2:
		fmt.Printf("\nВы выстрелили в дилера! ")

		bullet := g.weapon.Shot()

		switch bullet {
		case Live:
			delayDisplay("[БОЕВОЙ]\n", surpriseSpeed)
			delayDisplay("Дилер -1 жизнь.\n\n", gameLogDisplaySpeed)

			g.dealerHealth--
		case Blank:
			delayDisplay("[ХОЛОСТОЙ]\n", surpriseSpeed)
		}

		g.dealerMove = true
	default:
		return errors.New("invalid input")
	}

	time.Sleep(gameLogDisplaySpeed)

	return nil
}
