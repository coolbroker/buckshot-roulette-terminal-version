package main

import "math/rand/v2"

type bullet int

const (
	liveBullet bullet = iota
	blankBullet
)

type Weapon struct {
	bullets         []bullet
	nextBulletIndex int
}

func (w *Weapon) Load(firstRound bool) {
	if firstRound {
		w.bullets = []bullet{blankBullet, blankBullet, liveBullet}
		w.nextBulletIndex = rand.IntN(len(w.bullets))
		return
	}

	w.bullets = []bullet{}

	seed := 2 + rand.IntN(6+1)

	for range seed / 2 {
		w.bullets = append(w.bullets, []bullet{liveBullet, blankBullet}...)
	}

	if seed%2 == 1 {
		liveOrBlankSeed := rand.IntN(2)

		w.bullets = append(w.bullets, bullet(liveOrBlankSeed))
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
		if bullet == liveBullet {
			lives++
		}
	}

	return lives, len(w.bullets) - lives
}

func IsLive(bullet bullet) bool {
	if bullet == 0 {
		return true
	}
	return false
}
