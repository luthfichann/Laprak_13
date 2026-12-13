package main
import "fmt"
func main() {
	var kata string
	var tloop, count int
	var selesai bool
	fmt.Scan(&kata)
	fmt.Scan(&tloop)
	for selesai = false ; !selesai ; {
		fmt.Println(kata)
		count++
		selesai = count >= tloop
	}
}
	// count = 0
	// for count < tloop {
	// 	fmt.Println(kata)
	// 	count++
	// }


// PSEUDOCODE
// Program inputKata
// kamus
//     kata : string
//     tloop, count : integer
//     selesai : boolean
// algoritma
//     input(kata)
//     input(tloop)
//     count <- 0
//     repeat
//         output(kata)
//         count <- count + 1
//     until count >= tloop
// endprogram