package main
import (
	"fmt"
	"math"
)
func main() {
	var bilangan float64
	var batasAtas, nilaiSekarang int
	var selesai bool

	fmt.Scan(&bilangan)
	nilaiSekarang = int(math.Round(bilangan * 10))
	batasAtas = int(math.Ceil(bilangan)) * 10

	for selesai = false; !selesai; {
		nilaiSekarang++
		fmt.Println(float64(nilaiSekarang) / 10.0)
		selesai = nilaiSekarang >= batasAtas
	}
}