package data

import "list"

struct Product {
	ID       int
	Name     string
	Category string
	Price    float64
	Tags     []string
	InStock  bool
}

struct Sale {
	ProductID int
	Region    string
	Units     int
}

struct Employee {
	ID         int
	Name       string
	Department string
	Salary     int
	ManagerID  int?
}

// OrgUnit demonstrates strict *T and nilable *T? in struct fields.
struct OrgUnit {
	Name   string
	Lead   *Employee   // strict *T — always set for an active unit
	Parent *OrgUnit?   // *T? — nil for top-level units
}

var Products = []Product{
	{1, "Mechanical Keyboard", "Electronics", 129.99, []string{"peripheral", "gaming"}, true},
	{2, "Ergo Chair", "Furniture", 449.00, []string{"office", "ergonomic"}, true},
	{3, "USB-C Hub", "Electronics", 59.50, []string{"peripheral", "travel"}, true},
	{4, "Standing Desk", "Furniture", 699.00, []string{"office"}, false},
	{5, "Noise Cancelling Headphones", "Electronics", 299.00, []string{"audio", "travel"}, true},
	{6, "Monitor Arm", "Furniture", 89.99, []string{"office", "peripheral"}, true},
	{7, "Webcam 4K", "Electronics", 119.00, []string{"video", "remote"}, true},
	{8, "Desk Lamp", "Furniture", 45.00, []string{"office"}, true},
	{9, "Portable SSD 1TB", "Electronics", 109.99, []string{"storage", "travel"}, true},
	{10, "Bookshelf", "Furniture", 159.00, []string{"storage"}, false},
}

var Sales = []Sale{
	{1, "NA", 120}, {1, "EU", 85}, {2, "NA", 40}, {2, "APAC", 22},
	{3, "NA", 300}, {3, "EU", 150}, {5, "NA", 90}, {5, "EU", 110},
	{5, "APAC", 75}, {7, "NA", 55}, {9, "EU", 200}, {9, "APAC", 180},
	{4, "NA", 12}, {6, "EU", 65}, {8, "NA", 140},
}

var Employees = []Employee{
	{1, "Ada Lovelace", "Engineering", 185000, nil},
	{2, "Grace Hopper", "Engineering", 192000, 1},
	{3, "Alan Turing", "Research", 178000, 1},
	{4, "Katherine Johnson", "Research", 165000, 3},
	{5, "Margaret Hamilton", "Engineering", 188000, 1},
	{6, "Nikola Tesla", "Hardware", 155000, nil},
	{7, "Marie Curie", "Research", 171000, 3},
}

// FindEmployee looks up an employee; *Employee? is nil when id is missing.
func FindEmployee(id int) *Employee? {
	for i := range Employees {
		if Employees[i].ID == id {
			return &Employees[i]
		}
	}
	return nil
}

// EngineeringLead returns a verified non-nil *Employee (always present in seed data).
func EngineeringLead() *Employee {
	return &Employees[0]
}

// RootOrgUnit returns a sample org tree using strict *Employee and *OrgUnit? Parent.
func RootOrgUnit() *OrgUnit {
	lead := EngineeringLead()
	return &OrgUnit{
		Name:   "Engineering",
		Lead:   lead,
		Parent: nil,
	}
}

func ProductList() *list.List[Product] {
	return list.FromSlice(Products)
}

func TagLines() []string {
	return []string{
		"gaming peripheral office",
		"travel audio remote",
		"storage ergonomic furniture",
		"office video gaming",
	}
}

func DepartmentBudgets() map[string]int? {
	return map[string]int?{
		"Engineering": 500000,
		"Research":    350000,
		"Hardware":    200000,
	}
}
