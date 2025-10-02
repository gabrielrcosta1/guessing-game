package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Jogo da Avaliação ")
	fmt.Println("Um numero aleatorio sera sorteado, tente acertar, o numero é um inteiro entre0 e 100")
	scanner := bufio.NewScanner(os.Stdin)
	chutes := [10]int64{}
	x := rand.Int64N(101)
	for i := range chutes {
		fmt.Println("Qual seu chute?")
		scanner.Scan()
		chute := scanner.Text()
		chute = strings.TrimSpace(chute)
		chuteInt, err := strconv.ParseInt(chute, 10, 64)
		if err != nil {
			fmt.Println("O seu chute deve ser um numero inteiro")
			return
		}
		switch {
		case chuteInt < x:
			fmt.Println("Você errou, o numero sortedado é maior que", chuteInt)
		case chuteInt > x:
			fmt.Println("Você errou, o numero sortedado é menor que", chuteInt)
		case chuteInt == x:

			fmt.Printf(
				"Parabens, o número era: %d\n"+
					"Você acertou em %d tentivas\n"+
					"Suas tentivas: %v\n", x, i+1, chutes[:i])
			return
		}

		chutes[i] = chuteInt

	}
	fmt.Printf(
		"Infelizmente, você não acertou o numero, que era: %d\n"+
			"Você teve 10 tentivas.\n"+
			"Suas tentivas: %v\n", x, chutes)
}
