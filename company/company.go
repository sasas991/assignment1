package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("ID: %d, Name: %s, Hourly Rate: %.2f, Hours Worked: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}
