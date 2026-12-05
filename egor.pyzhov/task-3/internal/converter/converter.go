package converter

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

type Currency struct {
	NumCode  int     `json:"num_code"`
	CharCode string  `json:"char_code"`
	Value    float64 `json:"value"`
}

type xmlValute struct {
	NumCode  int    `xml:"NumCode"`
	CharCode string `xml:"CharCode"`
	Value    string `xml:"Value"`
}

type xmlValCurs struct {
	Valutes []xmlValute `xml:"Valute"`
}

func ReadXML(path string) ([]Currency, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input file: %w", err)
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	var doc xmlValCurs
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode xml: %w", err)
	}

	result := make([]Currency, 0, len(doc.Valutes))

	for _, v := range doc.Valutes {
		clean := strings.ReplaceAll(strings.TrimSpace(v.Value), ",", ".")

		value, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			return nil, fmt.Errorf("parse value of %q: %w", v.CharCode, err)
		}

		result = append(result, Currency{
			NumCode:  v.NumCode,
			CharCode: v.CharCode,
			Value:    value,
		})
	}

	return result, nil
}

func SortByValueDesc(list []Currency) {
	sort.Slice(list, func(i, j int) bool {
		return list[i].Value > list[j].Value
	})
}

func WriteJSON(path string, list []Currency) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	data, err := json.MarshalIndent(list, "", "    ")
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	return nil
}
