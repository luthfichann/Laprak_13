package main
import "fmt"

func main() {
    var target, donasi, total, jumlahDonatur int
    var selesai bool

    fmt.Scan(&target)

    for selesai = false; !selesai; {
        fmt.Scan(&donasi)
        total += donasi
        jumlahDonatur++
        fmt.Println("Donatur", jumlahDonatur, ": Menyumbang ", donasi, ". Total terkumpul :", total)
        selesai = total > target
    }

    fmt.Println("Target tercapai! Total donasi:", total, "dari", jumlahDonatur, "donatur.")
}
