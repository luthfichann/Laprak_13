package main
import "fmt"
func main() {
	var bilangan int
	var isPositive bool

	for isPositive = false; !isPositive; {
		fmt.Scan(&bilangan)
		isPositive = bilangan > 0
	}
	fmt.Print("Nilai ", bilangan, " merupakan bilangan bulat positif")
}

// Program validasiBilanganPositif
// kamus :
//     bilangan : integer
//     isPositive : boolean
// algoritma :
//     repeat
//         input(bilangan)
//     until bilangan > 0
//     output("Nilai ", bilangan, " merupakan bilangan bulat positif")
// endprogram