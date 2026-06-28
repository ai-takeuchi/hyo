package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"

	"github.com/ai-takeuchi/hyo/formula"
)

func readCsv(path string) [][]string {
	// ファイルを開く
	file, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// CSVリーダーの作成
	reader := csv.NewReader(file)

	// 全行を読み込む場合 (小〜中規模データ向け)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	return records
}

// RecordsToMap CSVのレコードをセル名のMAPに変換します
func RecordsToMap(records [][]string) map[string]string {
	result := make(map[string]string)

	for rowIndex, row := range records {
		for colIndex, cellValue := range row {
			// セル名を生成 (例: 0,0 -> "A1")
			cellName := formula.ToColumnName(colIndex) + fmt.Sprint(rowIndex+1)

			result[cellName] = cellValue
		}
	}
	return result
}
