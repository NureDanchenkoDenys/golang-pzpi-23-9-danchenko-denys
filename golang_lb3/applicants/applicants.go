package applicants

import (
	"encoding/json"
	"fmt"
	"os"
)

type Applicant struct {
	FullName           string  `json:"full_name"`
	BirthYear          int     `json:"birth_year"`
	ExamMarks          [3]int  `json:"exam_marks"`
	CertificateAverage float64 `json:"certificate_average"`
}

func Write(filename string, records []Applicant) error {
	data, err := json.MarshalIndent(records, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}

func Read(filename string) ([]Applicant, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var records []Applicant

	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}

	return records, nil
}

func Print(filename string) error {
	records, err := Read(filename)
	if err != nil {
		return err
	}

	for i, record := range records {
		fmt.Printf(
			"%d. %s | Рік: %d | Іспити: %v | Середній бал: %.2f\n",
			i+1,
			record.FullName,
			record.BirthYear,
			record.ExamMarks,
			record.CertificateAverage,
		)
	}

	return nil
}

func Delete(filename string, number int) error {
	records, err := Read(filename)
	if err != nil {
		return err
	}

	if number < 1 || number > len(records) {
		return fmt.Errorf("номер запису має бути від 1 до %d", len(records))
	}

	index := number - 1
	records = append(records[:index], records[index+1:]...)

	return Write(filename, records)
}

func Insert(filename string, number int, record Applicant) error {
	records, err := Read(filename)
	if err != nil {
		return err
	}

	if number < 1 || number > len(records)+1 {
		return fmt.Errorf(
			"позиція вставлення має бути від 1 до %d",
			len(records)+1,
		)
	}

	index := number - 1
	result := make([]Applicant, 0, len(records)+1)

	result = append(result, records[:index]...)
	result = append(result, record)
	result = append(result, records[index:]...)

	return Write(filename, result)
}
