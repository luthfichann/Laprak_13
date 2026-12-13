package main
import "fmt"

func main() {
	var bilangan, jumlahDigit int
	var selesai bool

	fmt.Scan(&bilangan)

	for selesai = false; !selesai; {
		bilangan = bilangan / 10
		jumlahDigit++
		selesai = bilangan <= 0
	}

	fmt.Println(jumlahDigit)
}