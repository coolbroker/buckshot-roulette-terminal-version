package main

import "math/rand/v2"

type bullet int

const (
	Live bullet = iota
	Blank
)

type Weapon struct {
	bullets         []bullet
	nextBulletIndex int
}

func (w *Weapon) Load(firstRound bool) {
	if firstRound {
		w.bullets = []bullet{Blank, Blank, Live}
		w.nextBulletIndex = rand.IntN(len(w.bullets))
		return
	}

	w.bullets = []bullet{}

	seed := 2 + rand.IntN(6+1)

	for range seed / 2 {
		w.bullets = append(w.bullets, []bullet{Live, Blank}...)
	}

	if seed%2 == 1 {
		liveOrBlank := rand.IntN(2)

		w.bullets = append(w.bullets, bullet(liveOrBlank))
	}

	w.nextBulletIndex = rand.IntN(len(w.bullets))
}

func (w *Weapon) Shot() bullet {
	bullet := w.bullets[w.nextBulletIndex]
	w.bullets = append(w.bullets[:w.nextBulletIndex], w.bullets[w.nextBulletIndex+1:]...)

	if len(w.bullets) > 0 {
		w.nextBulletIndex = rand.IntN(len(w.bullets))
	}

	return bullet
}

func (w *Weapon) GetLivesAndBlanks() (int, int) {
	lives := 0

	for _, bullet := range w.bullets {
		if bullet == Live {
			lives++
		}
	}

	return lives, len(w.bullets) - lives
}
