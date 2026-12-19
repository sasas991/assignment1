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

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()

	fullTime := FullTimeEmployee{
		ID:            1,
		Name:          "Alex",
		MonthlySalary: 500000,
	}

	partTime := PartTimeEmployee{
		ID:          2,
		Name:        "John",
		HourlyRate:  2500,
		HoursWorked: 80,
	}

	if err := company.AddEmployee(fullTime.ID, fullTime); err != nil {
		fmt.Println("Error:", err)
	}

	if err := company.AddEmployee(partTime.ID, partTime); err != nil {
		fmt.Println("Error:", err)
	}

	company.ListEmployees()
}
