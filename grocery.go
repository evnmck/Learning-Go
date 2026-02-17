package main

import (
	"fmt"
	"os"
	"os/exec"
	employeeHandler "showandtell/employeeHandlerPackage"
	role "showandtell/roleEnumPackage"
)

var inventory = map[string]float32{
	"Apples per lbs":       2.75,
	"Pack of 6 Bagels":     6.50,
	"Strawberries per lbs": 3.00,
	"Rice per lbs":         2.00,
	"Carton of Eggs":       2.25,
}

var inventoryHelper = map[string]string{
	"A": "Apples per lbs",
	"B": "Pack of 6 Bagels",
	"C": "Strawberries per lbs",
	"D": "Rice per lbs",
	"E": "Carton of Eggs",
}

func main() {

	if len(os.Args) > 1 {
		if len(os.Args[1]) > 1 && (os.Args[1][1] == 'e' || os.Args[1][1] == 'E') {
			fmt.Println("\nEMPLOYEE LOGIN")
			employeeHandler.Login()
			commandOptions()
		} else {
			fmt.Println("Unrecognized input.")
		}
	} else {
		fmt.Print("\n\nWelcome - please take a look at our invetory!\n")
		fmt.Print("\nA: Apples per lbs - $2.75\nB: Pack of 6 Bagels - $6.50\nC: Strawberries per lbs - $3.00\nD: Rice per lbs - $2.00\nE: Carton of Eggs - $2.25\n\n")
	}
}

func commandOptions() {
	var command string
	for {
		fmt.Print("\nHere's a list of commands: \n1: Logout\n2: Get Employee Info\n3: View All Employees\n")
		if employeeHandler.GetCurrentUser().Role == role.ADMIN {
			fmt.Print("4: Add Employee\n5: Remove Employee\n6: Update Employee Info")
		}
		fmt.Print("\n\nEnter Command Number: ")
		_, scanErr := fmt.Scan(&command)
		if scanErr != nil {
			fmt.Println(scanErr)
			os.Exit(1)
		}

		fmt.Println("\n---------------------------------------------------------------------------------------------------")
		if employeeHandler.GetCurrentUser().Role == role.ADMIN {
			adminCommands(command)
		} else {
			employeeCommands(command)
		}
		fmt.Println("\n---------------------------------------------------------------------------------------------------")

	}
}

func adminCommands(cmnd string) {
	switch cmnd {
	case "1":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
		fmt.Print("\nSELECTED: Logout\n\nLogging you out... Goodbye\n\n")
		employeeHandler.Logout()
		os.Exit(1)
	case "2":
		fmt.Println("\nSELECTED: Get Employee Info")
		employeeHandler.PrintCurrentEmployee()
	case "3":
		fmt.Println("\nSELECTED: View All Employees")
		employeeHandler.PrintEmployees()
	case "4":
		fmt.Println("Not Impletemented.")
	case "5":
		fmt.Println("Not Impletemented.")
	case "6":
		fmt.Println("Not Impletemented.")
	default:
		fmt.Println("Please enter a command from the list.")
	}
}

func employeeCommands(cmnd string) {
	switch cmnd {
	case "1":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
		fmt.Print("\nSELECTED: Logout\n\nLogging you out... Goodbye\n\n")
		employeeHandler.Logout()
		os.Exit(1)
	case "2":
		fmt.Println("\nSELECTED: Get Employee Info")
		employeeHandler.PrintCurrentEmployee()
	case "3":
		fmt.Println("\nSELECTED: View All Employees")
		employeeHandler.PrintEmployees()
	default:
		fmt.Println("Please enter a command from the list.")
	}
}
