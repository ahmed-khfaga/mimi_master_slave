package main

import "fmt"

type Record map[string]string

type Table struct {
	Name    string
	Columns []string
	Rows    []Record
}

// Create table
func CreateTable(name string, columns []string) {
	query := fmt.Sprintf("CREATE TABLE %s (", name)

	for i, col := range columns {
		if i > 0 {
			query += ", "
		}
		query += col + " NVARCHAR(100)"
	}

	query += ")"

	fmt.Println("Executing query:", query)

	_, err := db.Exec(query)
	if err != nil {
		fmt.Println(" ERROR:", err)
		return
	}

	fmt.Println(" Table created in DB")
}

// Insert data
func Insert(tableName string, record Record) {
	columns := ""
	values := ""

	i := 0
	for key, value := range record {
		if i > 0 {
			columns += ", "
			values += ", "
		}
		columns += key
		values += fmt.Sprintf("'%s'", value)
		i++
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, columns, values)

	fmt.Println("Executing:", query)

	_, err := db.Exec(query)
	if err != nil {
		fmt.Println("Insert error:", err)
		return
	}

	fmt.Println(" Inserted into DB")
}

// Select data
func Select(tableName string) []Record {
	query := fmt.Sprintf("SELECT * FROM %s", tableName)

	rows, err := db.Query(query)
	if err != nil {
		fmt.Println("❌ Select error:", err)
		return nil
	}
	defer rows.Close()

	columns, _ := rows.Columns()
	result := []Record{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		ptrs := make([]interface{}, len(columns))

		for i := range values {
			ptrs[i] = &values[i]
		}

		err := rows.Scan(ptrs...)
		if err != nil {
			fmt.Println("❌ Scan error:", err)
			continue
		}

		record := Record{}

		for i, col := range columns {
			val := values[i]

			switch v := val.(type) {
			case []byte:
				record[col] = string(v)
			case string:
				record[col] = v
			case int64:
				record[col] = fmt.Sprintf("%d", v)
			case float64:
				record[col] = fmt.Sprintf("%f", v)
			default:
				record[col] = fmt.Sprintf("%v", v)
			}
		}

		result = append(result, record)
	}

	return result
}

func DropTable(tableName string) error {
	query := fmt.Sprintf("DROP TABLE %s", tableName)

	fmt.Println("Executing:", query)

	_, err := db.Exec(query)
	return err
}

func DeleteRow(tableName string, id string) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = '%s'", tableName, id)

	fmt.Println("Executing:", query)

	_, err := db.Exec(query)
	return err
}
