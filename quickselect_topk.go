// Top-K negara dengan pertumbuhan populasi absolut terbesar
// memakai Quickselect iteratif vs rekursif.
// Jalankan: go run main.go world_population.csv
package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Negara struct {
	Nama  string
	Delta float64 // populasi tahun akhir - tahun awal
}

type Algoritma func(a []Negara, k int)

// ================= QUICKSELECT =================

// partisi (Lomuto): pivot = elemen terakhir. Yang lebih besar dari pivot
// dipindah ke kiri. Hasil: posisi akhir pivot. Biaya O(n).
func partisi(a []Negara, low, high int) int {
	pivot := a[high].Delta
	i := low
	for j := low; j < high; j++ {
		if a[j].Delta > pivot {
			a[i], a[j] = a[j], a[i]
			i++
		}
	}
	a[i], a[high] = a[high], a[i]
	return i
}

// Setelah selesai, a[0:k] berisi k negara dengan Delta terbesar (belum urut).
func quickselectIteratif(a []Negara, k int) {
	low, high, target := 0, len(a)-1, k-1
	for low < high {
		p := partisi(a, low, high)
		if p == target {
			return
		} else if p > target {
			high = p - 1
		} else {
			low = p + 1
		}
	}
}

func rekursif(a []Negara, low, high, target int) {
	if low >= high { // basis
		return
	}
	p := partisi(a, low, high)
	if p > target {
		rekursif(a, low, p-1, target)
	} else if p < target {
		rekursif(a, p+1, high, target)
	}
}

func quickselectRekursif(a []Negara, k int) { rekursif(a, 0, len(a)-1, k-1) }

// ================= DATASET =================

// kode baris gabungan wilayah/kelompok pendapatan (bukan negara)
const kodeAgregat = "AFE AFW ARB CSS CEB EAR EAS EAP TEA EMU ECS ECA TEC EUU FCS HPC HIC IBD IBT IDB IDX IDA LTE LCN LAC TLA LDC LMY LIC LMC MEA MNA TMN MIC NAC INX OED OSS PSS PST PRE SST SAS TSA SSF SSA TSS UMC WLD"

var polaTahun = regexp.MustCompile(`(19|20)\d\d`)

func angka(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), 64)
	return v, err == nil
}

// bacaCSV mendukung format melebar (kolom "2022 Population", "2000", dst.)
// dan format memanjang (kolom Country, Year, Population).
// Hasil: data[negara][tahun] = populasi
func bacaCSV(path string) (map[string]map[int]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("CSV kosong")
	}

	kolNama, kolTahun, kolPop := -1, -1, -1
	kolKode := -1
	kolWide := map[int]int{} // indeks kolom -> tahun
	for i, h := range rows[0] {
		h = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		isNama := strings.Contains(h, "country") || h == "name" || h == "location" || h == "entity"
		if kolNama < 0 && isNama && !strings.Contains(h, "code") {
			kolNama = i
		}
		if h == "country code" {
			kolKode = i
		}
		if h == "year" {
			kolTahun = i
		}
		if h == "population" {
			kolPop = i
		}
		bukanPop := strings.Contains(h, "density") || strings.Contains(h, "growth") ||
			strings.Contains(h, "rank") || strings.Contains(h, "%")
		if t := polaTahun.FindString(h); t != "" && !bukanPop {
			kolWide[i], _ = strconv.Atoi(t)
		}
	}
	panjang := kolTahun >= 0 && kolPop >= 0
	if kolNama < 0 || (!panjang && len(kolWide) < 2) {
		return nil, fmt.Errorf("kolom tidak dikenali, header: %v", rows[0])
	}

	data := map[string]map[int]float64{}
	simpan := func(nama string, tahun int, s string) {
		if v, ok := angka(s); ok && nama != "" {
			if data[nama] == nil {
				data[nama] = map[int]float64{}
			}
			data[nama][tahun] = v
		}
	}
	for _, row := range rows[1:] {
		if len(row) < len(rows[0]) {
			continue
		}
		if kolKode >= 0 && row[kolKode] != "" && strings.Contains(kodeAgregat, row[kolKode]) {
			continue // lewati agregat seperti "World" atau "High income"
		}
		nama := strings.TrimSpace(row[kolNama])
		if panjang {
			if t, ok := angka(row[kolTahun]); ok {
				simpan(nama, int(t), row[kolPop])
			}
		} else {
			for i, t := range kolWide {
				simpan(nama, t, row[i])
			}
		}
	}
	return data, nil
}

func daftarTahun(data map[string]map[int]float64) []int {
	set := map[int]bool{}
	for _, m := range data {
		for t := range m {
			set[t] = true
		}
	}
	var hasil []int
	for t := range set {
		hasil = append(hasil, t)
	}
	sort.Ints(hasil)
	return hasil
}

func hitungDelta(data map[string]map[int]float64, awal, akhir int) []Negara {
	var hasil []Negara
	for nama, m := range data {
		a, ok1 := m[awal]
		b, ok2 := m[akhir]
		if ok1 && ok2 {
			hasil = append(hasil, Negara{nama, b - a})
		}
	}
	// urutan tetap (by nama) supaya hasil konsisten tiap dijalankan
	sort.Slice(hasil, func(i, j int) bool { return hasil[i].Nama < hasil[j].Nama })
	return hasil
}

// ================= PENGUJIAN =================

// buatInput membuat data berukuran n. Jika n > jumlah negara, data diulang
// dengan sedikit variasi (data sintetis).
func buatInput(asli []Negara, n, k int, skenario string) []Negara {
	rng := rand.New(rand.NewSource(int64(n))) // seed tetap: adil untuk kedua algoritma
	a := make([]Negara, n)
	for i := range a {
		a[i] = asli[i%len(asli)]
		if i >= len(asli) {
			a[i].Delta += rng.Float64() * 1000
		}
	}
	rng.Shuffle(n, func(i, j int) { a[i], a[j] = a[j], a[i] })
	switch skenario {
	case "terburuk": // sudah urut menurun -> pivot selalu yang terkecil
		sort.Slice(a, func(i, j int) bool { return a[i].Delta > a[j].Delta })
	case "terbaik": // pivot pertama langsung elemen ke-k
		b := append([]Negara(nil), a...)
		sort.Slice(b, func(i, j int) bool { return b[i].Delta > b[j].Delta })
		for i := range a {
			if a[i] == b[k-1] {
				a[i], a[n-1] = a[n-1], a[i]
				break
			}
		}
	}
	return a
}

// ukur mengulang eksekusi minimal 20 ms lalu dirata-rata (hasil: mikrodetik).
// Waktu salin data ikut terhitung, sama besar untuk kedua algoritma.
func ukur(f Algoritma, input []Negara, k int) float64 {
	buf := make([]Negara, len(input))
	ulang := 0
	mulai := time.Now()
	for time.Since(mulai) < 20*time.Millisecond {
		copy(buf, input)
		f(buf, k)
		ulang++
	}
	return float64(time.Since(mulai).Nanoseconds()) / float64(ulang) / 1000
}

// ================= ANTARMUKA =================

var in = bufio.NewScanner(os.Stdin)

func tanya(pesan string) string {
	fmt.Print(pesan)
	if !in.Scan() {
		os.Exit(0)
	}
	return strings.TrimSpace(in.Text())
}

func tanyaAngka(pesan string, min, max int) int {
	for {
		v, err := strconv.Atoi(tanya(pesan))
		if err == nil && v >= min && v <= max {
			return v
		}
		fmt.Printf("Masukkan angka %d sampai %d.\n", min, max)
	}
}

func tampilTopK(asli []Negara, n, k int, nama string, f Algoritma) {
	input := buatInput(asli, n, k, "rata-rata")
	hasil := append([]Negara(nil), input...)
	f(hasil, k)
	top := hasil[:k]
	sort.Slice(top, func(i, j int) bool { return top[i].Delta > top[j].Delta }) // hanya untuk tampilan
	fmt.Printf("\nTop-%d (%s, n=%d)\n", k, nama, n)
	for i, x := range top {
		fmt.Printf("%3d. %-32s %+15.0f\n", i+1, x.Nama, x.Delta)
	}
	fmt.Printf("Running time: %.3f mikrodetik\n", ukur(f, input, k))
}

func bandingkan(asli []Negara, k int) {
	var ukuran []int
	for {
		ukuran = nil
		teks := tanya("Daftar input size, pisahkan spasi (Enter = default): ")
		if teks == "" {
			teks = "1 10 20 50 100 200 500 1000 2000 5000"
		}
		valid := true
		for _, s := range strings.Fields(teks) {
			n, err := strconv.Atoi(s)
			if err != nil || n < 1 || n > 100000 {
				valid = false
				break
			}
			ukuran = append(ukuran, n)
		}
		if valid {
			break
		}
		fmt.Println("Isi dengan angka 1 sampai 100000.")
	}
	fmt.Println("Skenario: 1. Rata-rata  2. Terburuk  3. Terbaik")
	skenario := []string{"rata-rata", "terburuk", "terbaik"}[tanyaAngka("Pilih: ", 1, 3)-1]

	var iter, rek []float64
	maks := 0.0
	fmt.Printf("\nSkenario %s, K=%d (satuan mikrodetik)\n", skenario, k)
	fmt.Println("+--------+----------------+----------------+")
	fmt.Println("|      n |       Iteratif |       Rekursif |")
	fmt.Println("+--------+----------------+----------------+")
	for _, n := range ukuran {
		kn := min(k, n) // K tidak boleh melebihi n
		input := buatInput(asli, n, kn, skenario)
		a := ukur(quickselectIteratif, input, kn)
		b := ukur(quickselectRekursif, input, kn)
		iter, rek = append(iter, a), append(rek, b)
		maks = max(maks, a, b)
		fmt.Printf("| %6d | %14.3f | %14.3f |\n", n, a, b)
	}
	fmt.Println("+--------+----------------+----------------+")

	fmt.Println("\nGRAFIK RUNNING TIME (# = iteratif, * = rekursif)")
	for i, n := range ukuran {
		fmt.Printf("%6d | %s %.2f\n", n, strings.Repeat("#", int(iter[i]/maks*50)+1), iter[i])
		fmt.Printf("       | %s %.2f\n", strings.Repeat("*", int(rek[i]/maks*50)+1), rek[i])
	}

	// simpan untuk dibuat grafik di laporan (Excel)
	file := "hasil_" + skenario + ".csv"
	out, err := os.Create(file)
	if err != nil {
		fmt.Println("Gagal menyimpan:", err)
		return
	}
	defer out.Close()
	fmt.Fprintln(out, "n,iteratif_us,rekursif_us")
	for i, n := range ukuran {
		fmt.Fprintf(out, "%d,%.3f,%.3f\n", n, iter[i], rek[i])
	}
	fmt.Println("\nTersimpan ke", file)
}

func main() {
	path := "world_population.csv"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, err := bacaCSV(path)
	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}
	tahun := daftarTahun(data)
	if len(tahun) < 2 {
		fmt.Println("Dataset harus punya minimal 2 tahun.")
		return
	}

	var asli []Negara
	var awal, akhir, k int
	atur := func() {
		for {
			fmt.Println("\nTahun tersedia:", tahun)
			awal = tanyaAngka("Tahun awal : ", tahun[0], tahun[len(tahun)-1])
			akhir = tanyaAngka("Tahun akhir: ", tahun[0], tahun[len(tahun)-1])
			asli = hitungDelta(data, awal, akhir)
			if awal < akhir && len(asli) > 0 {
				break
			}
			fmt.Println("Pilih dua tahun dari daftar, awal < akhir.")
		}
		k = tanyaAngka("Nilai K (Top-K): ", 1, len(asli))
	}
	atur()

	for {
		fmt.Printf("\n===== TOP-%d PERTUMBUHAN POPULASI %d-%d (%d negara) =====\n", k, awal, akhir, len(asli))
		fmt.Println("1. Quickselect Iteratif")
		fmt.Println("2. Quickselect Rekursif")
		fmt.Println("3. Perbandingan (tabel + grafik)")
		fmt.Println("4. Ganti tahun / K")
		fmt.Println("0. Keluar")
		switch tanya("Pilih menu: ") {
		case "1":
			n := tanyaAngka("Input size n: ", k, 100000)
			tampilTopK(asli, n, k, "iteratif", quickselectIteratif)
		case "2":
			n := tanyaAngka("Input size n: ", k, 100000)
			tampilTopK(asli, n, k, "rekursif", quickselectRekursif)
		case "3":
			bandingkan(asli, k)
		case "4":
			atur()
		case "0":
			return
		default:
			fmt.Println("Menu tidak ada.")
		}
	}
}
