package data

import "list"

type Product struct {
	ID       int
	Name     string
	Category string
	Price    float64
	Tags     []string
	InStock  bool
}

type Sale struct {
	ProductID int
	Region    string
	Units     int
}

type Employee struct {
	ID         int
	Name       string
	Department string
	Salary     int
	ManagerID  int?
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
	{2, "Grace Hopper", "Engineering", 192000, intPtr(1)},
	{3, "Alan Turing", "Research", 178000, intPtr(1)},
	{4, "Katherine Johnson", "Research", 165000, intPtr(3)},
	{5, "Margaret Hamilton", "Engineering", 188000, intPtr(1)},
	{6, "Nikola Tesla", "Hardware", 155000, nil},
	{7, "Marie Curie", "Research", 171000, intPtr(3)},
}

func intPtr(n int) *int {
	p := new(int)
	*p = n
	return p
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

func DepartmentBudgets() map[string]int {
	return map[string]int{
		"Engineering": 500000,
		"Research":    350000,
		"Hardware":    200000,
	}
}
