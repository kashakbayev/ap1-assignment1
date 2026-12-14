package company

import "fmt"

func Demo() {
	c := NewCompany()

	addAndReport(c, 1, FullTimeEmployee{ID: 1, Name: "Ali", MonthlySalary: 1250.50})
	addAndReport(c, 2, PartTimeEmployee{ID: 2, Name: "Dana", HourlyRate: 12.75, HoursWorked: 20})
	addAndReport(c, 3, FullTimeEmployee{ID: 3, Name: "Timur", MonthlySalary: 980.00})
	addAndReport(c, 1, PartTimeEmployee{ID: 1, Name: "Copy", HourlyRate: 10.00, HoursWorked: 5})

	fmt.Println("=== Employees ===")
	c.ListEmployees()
}

func addAndReport(c *Company, id uint64, e Employee) {
	if err := c.AddEmployee(id, e); err != nil {
		fmt.Println("Error:", err)
	}
}
