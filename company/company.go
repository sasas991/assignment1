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
