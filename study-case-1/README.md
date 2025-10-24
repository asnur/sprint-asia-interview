# Study Case 1: Grading Students Algorithm

## 📝 Deskripsi

Program ini mengimplementasikan algoritma untuk membulatkan nilai siswa berdasarkan aturan tertentu. Algoritma ini membantu dalam sistem penilaian akademik untuk memberikan kebijakan pembulatan nilai yang adil.

## 🎯 Problem Statement

Anda diminta untuk membuat fungsi yang akan membulatkan nilai siswa berdasarkan aturan berikut:

1. Jika nilai kurang dari 38, nilai tetap tidak berubah (karena dianggap nilai gagal)
2. Jika nilai >= 38:
   - Hitung kelipatan 5 berikutnya
   - Jika selisih antara nilai dan kelipatan 5 berikutnya kurang dari 3, bulatkan ke kelipatan 5 tersebut
   - Jika selisih >= 3, nilai tetap tidak berubah

## 💡 Solusi

### Algoritma

```
Untuk setiap nilai:
1. Jika nilai < 38: tidak ada pembulatan
2. Jika nilai >= 38:
   a. Hitung kelipatan 5 berikutnya: ((nilai / 5) + 1) * 5
   b. Hitung selisih: kelipatan 5 - nilai
   c. Jika selisih < 3: bulatkan ke kelipatan 5
   d. Jika selisih >= 3: nilai tetap
```

### Contoh Kasus

| Input | Kelipatan 5 Berikutnya | Selisih | Output | Keterangan |
|-------|------------------------|---------|--------|------------|
| 73    | 75                     | 2       | 75     | Dibulatkan (selisih < 3) |
| 67    | 70                     | 3       | 67     | Tidak dibulatkan (selisih = 3) |
| 38    | 40                     | 2       | 40     | Dibulatkan (selisih < 3) |
| 33    | -                      | -       | 33     | Tidak dibulatkan (nilai < 38) |

## 🛠 Teknologi

- **Language**: Go 1.23.0
- **Standard Library**: fmt

## 📦 Instalasi

### Prerequisites

- Go 1.23.0 atau lebih tinggi

Cek versi Go:
```bash
go version
```

### Clone Repository

```bash
git clone <repository-url>
cd sprint-asia-interview/study-case-1
```

## 🚀 Cara Menjalankan

### Menjalankan Program

```bash
go run main.go
```

### Output yang Diharapkan

```
75
67
40
33
```

### Menjalankan dengan Input Custom

Edit file `main.go` dan ubah nilai pada variabel `input`:

```go
func main() {
    // Ubah input sesuai kebutuhan
    input := []int{73, 67, 38, 33}
    
    result := gradingStudents(input)
    for _, r := range result {
        fmt.Println(r)
    }
}
```

## 📚 Penjelasan Kode

### Fungsi `gradingStudents`

```go
func gradingStudents(grades []int) []int {
    for i, grade := range grades {
        if grade >= 38 {
            // Hitung kelipatan 5 berikutnya
            nextMultiple := ((grade / 5) + 1) * 5
            
            // Jika selisih < 3, bulatkan
            if nextMultiple-grade < 3 {
                grades[i] = nextMultiple
            }
        }
    }
    return grades
}
```

**Cara Kerja:**
1. Loop melalui setiap nilai dalam array
2. Cek apakah nilai >= 38
3. Hitung kelipatan 5 berikutnya dengan formula: `((grade / 5) + 1) * 5`
   - Contoh: `73 / 5 = 14` (pembulatan ke bawah karena integer)
   - `14 + 1 = 15`
   - `15 * 5 = 75`
4. Jika selisih kurang dari 3, update nilai dengan kelipatan 5
5. Return array hasil

### Kompleksitas

- **Time Complexity**: O(n) - dimana n adalah jumlah nilai dalam array
- **Space Complexity**: O(1) - tidak menggunakan ruang tambahan (in-place modification)

## 🧪 Test Cases

### Test Case 1: Basic Cases
**Input:** `[73, 67, 38, 33]`  
**Output:** `[75, 67, 40, 33]`

### Test Case 2: Edge Cases
**Input:** `[84, 29, 37, 38, 39, 40]`  
**Output:** `[85, 29, 37, 40, 40, 40]`

**Penjelasan:**
- `84 -> 85` (selisih 1)
- `29 -> 29` (kurang dari 38)
- `37 -> 37` (kurang dari 38)
- `38 -> 40` (selisih 2)
- `39 -> 40` (selisih 1)
- `40 -> 40` (sudah kelipatan 5)

### Test Case 3: No Rounding Needed
**Input:** `[100, 95, 90, 85, 80]`  
**Output:** `[100, 95, 90, 85, 80]`

## 📊 Diagram Alir

```
START
  ↓
Untuk setiap nilai dalam array
  ↓
Apakah nilai >= 38? ──NO──→ Nilai tetap
  ↓ YES
Hitung kelipatan 5 berikutnya
  ↓
Hitung selisih
  ↓
Apakah selisih < 3? ──NO──→ Nilai tetap
  ↓ YES
Bulatkan ke kelipatan 5
  ↓
Lanjut ke nilai berikutnya
  ↓
END
```

## 🔍 Catatan Penting

1. **Nilai Gagal**: Nilai di bawah 38 dianggap gagal dan tidak akan dibulatkan
2. **Pembulatan Hanya Naik**: Algoritma hanya membulatkan ke atas, tidak pernah ke bawah
3. **Kelipatan 5**: Pembulatan selalu ke kelipatan 5 terdekat
4. **Batas Pembulatan**: Hanya membulatkan jika selisih kurang dari 3

## 👨‍💻 Author

Asnur Ramdani

## 📄 License

This project is created for interview purposes at Sprint Asia.
