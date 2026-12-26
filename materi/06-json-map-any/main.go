package main

import (
	"encoding/json"
	"fmt"
)

func main() {
	teks := `{"nama": "Sinta", "umur": 21, "hobi": ["baca", "lari"]}`
	var data map[string]any
	if err := json.Unmarshal([]byte(teks), &data); err != nil {
		fmt.Println("JSON salah:", err)
		return
	}
	fmt.Println(data["nama"])
	fmt.Printf("%T\n", data["umur"])//angka json menjadi float64
	//tambahan pas pelatihan
	fmt.Println(data["hobi"])

	umur := data["umur"].(float64)
	fmt.Println("tahun depan:", umur+1)
	fmt.Println(data["umur"])

}