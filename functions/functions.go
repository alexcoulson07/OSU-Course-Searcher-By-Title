package functions

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var db *sql.DB

type CourseResult struct {
	CourseCode string `json:"course_code"`
	Title      string `json:"title"`
	SubjCode   string `json:"subj_code"`
}

type CourseResults []CourseResult

func InitDb() error {
	err := godotenv.Load()
	if err != nil {
		return err
	}
	user := os.Getenv("USER")
	password := os.Getenv("PASSWORD")
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	database := os.Getenv("DATABASE")
	dataSource := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", user, password, host, port, database)
	db, err = sql.Open("mysql", dataSource)
	if err != nil {
		return err
	}
	return db.Ping()
}

func GetOSUCoursesByTitle(search string, resultsPerPage, offset int) (CourseResults, error) {
	query := `
			SELECT 
					course_code, subj_code, title
			FROM
				courses
			WHERE
				sgbi_code = '003210'
					AND LOCATE(?, title) > 0
			ORDER BY (LOCATE(?, title) = 1) DESC , title , course_code
			LIMIT ? OFFSET ?
    `
	data := CourseResults{}                                              // Will hold returned rows data
	rows, err := db.Query(query, search, search, resultsPerPage, offset) // query databse
	if err != nil {                                                      // error handle query
		return nil, err
	}
	defer rows.Close() // close rows after done with function
	var course_code, subj_code, title string
	for rows.Next() { // extract data from rows
		err := rows.Scan(&course_code, &subj_code, &title)
		if err != nil { // error handle rows
			return nil, err
		}
		// add course to result
		data = append(data, CourseResult{course_code, title, subj_code})
	}
	if err := rows.Err(); err != nil { // Final error check
		return nil, err
	}
	return data, nil
}
