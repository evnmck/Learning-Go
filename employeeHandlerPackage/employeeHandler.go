package employeeHandler

import (
	"fmt"
	"os"
	role "showandtell/roleEnumPackage"
	"strconv"
	"strings"
)

type Employee struct {
	Id    int
	Name  string
	Pin   int
	Login bool
	Role  role.Role
}

var currUserId = -1

var employees = make(map[int]Employee)

const filename = "./files/employees.txt"

func loadtEmployees() {
	employeesInfo, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error loading employee info.")
	}
	employeeInfo := strings.Split(string(employeesInfo), "\n")
	for i := 0; i < len(employeeInfo); i++ {
		values := strings.Split(employeeInfo[i], ",")
		id, _ := strconv.Atoi(values[0])
		name := strings.TrimSpace(values[1])
		pin, _ := strconv.Atoi(strings.TrimSpace(values[2]))
		login, _ := strconv.ParseBool(strings.TrimSpace(values[3]))
		roleInt, _ := strconv.Atoi(strings.TrimSpace(values[4]))

		employees[id] = Employee{Id: id, Name: name, Pin: pin, Login: login, Role: role.Role(roleInt)}
	}
}

func GetEmployees() map[int]Employee {
	loadtEmployees()
	return employees
}

func GetEmployee(id int) Employee {
	return employees[id]
}

func GetCurrentUser() Employee {
	return employees[currUserId]
}

func UpdateEmployee(employee Employee) {

}

func AddEmployee(employee Employee) {
	employees[employee.Id] = employee
}

func DeleteEmployee(employeeId int) {

}

func ToString() string {
	//brute force way to update file
	//go thru and update every employe line
	//better approach would be to update individual lines
	//in a db we can update by unique id but files do not have this ability
	//need to find a way to update or delete a speficic line and if it does not exist then add it in
	var sb strings.Builder
	for k, v := range employees {
		sb.WriteString(strconv.Itoa(k))
		sb.WriteString(", ")
		sb.WriteString(v.Name)
		sb.WriteString(", ")
		sb.WriteString(strconv.Itoa(v.Pin))
		sb.WriteString(", ")
		sb.WriteString(strconv.FormatBool(v.Login))
		sb.WriteString(", ")
		sb.WriteString(strconv.Itoa(v.Role.EnumIndex()))
	}
	return sb.String()
}

func updateEmployeeFile() bool {
	/* 	err := os.WriteFile("./files/employees.txt", toString())
	   	if err != nil {
	   		fmt.Println(err)
	   		return false
	   	} */
	return true
}

func PrintCurrentEmployee() {
	curr := GetCurrentUser()
	fmt.Println("\nHere's you current info:")
	fmt.Println("Id:  ", curr.Id)
	fmt.Println("Name: ", curr.Name)
	fmt.Println("Role: ", curr.Role)
}

func PrintEmployees() {
	for k, v := range employees {
		fmt.Print("Id: ", k, ", Name: ", v.Name, ", Role: ", v.Role)
		if v.Login {
			fmt.Print(", Status - Online")
		} else {
			fmt.Print(", Status - Offline")
		}
		if currUserId == k {
			fmt.Print("[CURRENT USER]\n")
		} else {
			fmt.Println()
		}
	}
}

func Login() {
	loadtEmployees()
	count := 0
	for !isValidEmployee() {
		if count < 2 {
			fmt.Println("\nIncorrect pin please try again.")
			count++
		} else {
			fmt.Println("\nPlease speak with you manager to reset you pin.")
			os.Exit(1)
		}
	}
}

func Logout() {
	//update status to offline
}

func isValidEmployee() bool {
	fmt.Print("Please enter your pin: ")
	var strPin string
	_, scanErr := fmt.Scan(&strPin)
	if scanErr != nil {
		fmt.Println(scanErr)
		os.Exit(1)
	}

	pin, err := strconv.Atoi(strPin)
	if err != nil {
		return false
	}

	for k, v := range employees {
		if v.Pin == pin {
			fmt.Print("\nWelcome, ", v.Name, "\n")
			currUserId = k
			v.Login = true
			employees[k] = v
			return true
		}
	}
	return false
}
