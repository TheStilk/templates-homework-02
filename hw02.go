package main

import (
	"fmt"
	"sort"
)

// DRY --- Don't repaet yourself

func log(level, message string) {
	fmt.Printf("[%s] %s\n", level, message)
}

func LogError(message string) { log("Error", message) }
func LogWarning(message string) { log("Warning", message) }
func LogInfo(message string) { log("Info", message) }

const dbConnection = "Server=192.168.1.99;Database=PostgresSQl;UserID=mad;Password=12345678"

type DatabaseService struct {}

func (db *DatabaseService) Connect() {
	_ = dbConnection
	fmt.Printf("Connection to database...\n")
}

type LoggingService struct {}

func (lg *LoggingService) Log(message string) {
	_ = dbConnection
	fmt.Printf("Logged to database!\n")
}



// KISS --- Keep it simple, stupid

func ProcessNumber(number []int) {
	if len(number) == 0 {
		return
	}

	for _, n  := range number {
		if n > 0 {
			fmt.Printf("%d\n", n)
		}
	}
}

func PrintPossitiveNumbers(number []int) {
	var possitive []int

	for _, n := range number {
		if n > 0 {
			possitive = append(possitive, n)
		}
	}

	sort.Ints(possitive)

	for _, n := range possitive {
		fmt.Printf("%d\n", n)
	}
}

func Divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a/b
}



// YAGNI --- You arent gonna need it

type User struct {
	Name string
	Email string
	Address string
}

func ReadFile(filePath string) string {
  // тут типо дожнен читаться файл  
	return "file content"
}

type ReportGenerator struct {}

func (r *ReportGenerator) GenerateHTMLReport() {
    println("Generating HTML report...")
}

func (r *ReportGenerator) GeneratePdfReport() {
    println("Generating PDF report...")
}

// Про Excel я не забыл, он просто не нужен :)



func main() {
    // DRY
    LogInfo("Starting app...")
    LogError("Fake error for demo")
    
    db := &DatabaseService{}
    db.Connect()
    
    logger := &LoggingService{}
    logger.Log("User action logged")

    // KISS
    ProcessNumber([]int{-1, 0, 5, -3, 10})
    PrintPossitiveNumbers([]int{3, -1, 4, 1, 5, -9})
    fmt.Println("10 / 0 =", Divide(10, 0))

    // YAGNI
    user := User{Name: "Mad", Email: "mad@thestilk.org"}
    fmt.Printf("User: %+v\n", user)

    content := ReadFile("data.txt")
    fmt.Println("Read:", content)

    reportGen := &ReportGenerator{}
    reportGen.GeneratePdfReport()
}
