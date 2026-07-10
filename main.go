// SyntaxExample exercises Go fork features documented in go/doc/new_features/.
//
// Run from SyntaxExample/:
//
//	$env:GOROOT = "..\go"
//	$env:GOPATH = "..\gopath"
//	..\go\bin\go.exe run .
package main

import (
	"errors"
	"fmt"
	"linq"
	"set"
	"strings"

	"syntaxexample/data"
	"syntaxexample/db"
	"syntaxexample/ext"
	"syntaxexample/matrix"
	"syntaxexample/overload"
	"syntaxexample/person"
	"syntaxexample/personext"
)

enum demoSection {
	Syntax { docRef string, featureCount int }
	MatrixOps { size int, operators []string }
	Overloading { overloads int, defaultArgs bool }
	Extensions { foreign bool, predeclared bool }
	LinqCatalog { dataset string, rowCount int }
	LinqEmployees { joinKinds []string }
	Sqlite { driver string, inMemory bool }
	DataStructures { list bool, set bool }
	Skipped(string)
	Numbered = 99
}

func demoSections() []demoSection {
	return []demoSection{
		Syntax{docRef: "nilable_types.md + nilable_pointer_types.md", featureCount: 8},
		MatrixOps{size: 2, operators: []string{"+", "-", "*", "[]", "++"}},
		Overloading{overloads: 4, defaultArgs: true},
		Extensions{foreign: true, predeclared: true},
		LinqCatalog{dataset: "products", rowCount: len(data.Products)},
		LinqEmployees{joinKinds: []string{"inner", "lookup", "group"}},
		Sqlite{driver: "modernc.org/sqlite", inMemory: true},
		DataStructures{list: true, set: true},
	}
}

func sectionTitle(section demoSection) string {
	return switch section {
	case Syntax { docRef, featureCount }:
		fmt.Sprintf("syntax (%s, %d features)", docRef, featureCount)
	case MatrixOps { size, operators }:
		fmt.Sprintf("matrix %dx%d (%s)", size, size, strings.Join(operators, " "))
	case Overloading { overloads, defaultArgs }:
		if defaultArgs { fmt.Sprintf("function overloading (%d forms) + default arguments", overloads) } else { fmt.Sprintf("function overloading (%d forms)", overloads) }
	case Extensions { foreign, predeclared }:
		fmt.Sprintf("extensions (foreign=%v, predeclared=%v)", foreign, predeclared)
	case LinqCatalog { dataset, rowCount }:
		fmt.Sprintf("LINQ on %s (%d rows)", dataset, rowCount)
	case LinqEmployees { joinKinds }:
		fmt.Sprintf("LINQ joins (%s)", strings.Join(joinKinds, ", "))
	case Sqlite { driver, inMemory }:
		fmt.Sprintf("SQLite via %s (memory=%v)", driver, inMemory)
	case DataStructures { list, set }:
		fmt.Sprintf("containers (list=%v, set=%v)", list, set)
	case Skipped(reason):
		"skipped: " + reason
	case Numbered:
		"numbered section (99)"
	}
}

struct categorySummary {
	Category   string
	Count      int
	AvgPrice   float64
	MaxPrice   float64
	InStockPct float64
}

struct readerStat {
	Reader    string
	TotalDays int
	BookCount int
}

func main() {
	if _, err := run(); err != nil {
		panic(err)
	}
	fmt.Println("\nAll SyntaxExample demos completed successfully.")
}

func run() int! {
	for _, section := range demoSections() {
		fmt.Printf("\n=== %s ===\n", sectionTitle(section))
		printSection(section)!
	}
	return 0
}

func printSection(section demoSection) int! {
	switch section {
	case Syntax {}:
		demoSyntax()!
	case MatrixOps {}:
		demoMatrix()
	case Overloading {}:
		demoOverloading()
	case Extensions {}:
		demoExtensions()
	case LinqCatalog {}:
		demoLinqCatalog()
	case LinqEmployees {}:
		demoLinqEmployees()
	case Sqlite {}:
		demoSqlite()!
	case DataStructures {}:
		demoDataStructures()
	case Skipped(_):
		fmt.Println("  (section skipped)")
	case Numbered:
		fmt.Println("  (numbered section placeholder)")
	}
	return 0
}

func demoSyntax() error {
	// if expression
	parity := if 42 % 2 == 0 { "even" } else { "odd" }
	fmt.Println("  42 is", parity)

	// switch expression on struct-style enum variant (field binding)
	probe := demoSection.MatrixOps{size: 2, operators: []string{"+", "*"}}
	kind := switch probe {
	case MatrixOps { size, operators }:
		fmt.Sprintf("matrix %dx%d with %d operators", size, size, len(operators))
	case Syntax { docRef, _ }:
		docRef
	default:
		"other"
	}
	fmt.Println("  enum struct pattern:", kind)

	// switch expression on tuple variant + explicit discriminant
	skipLabel := switch Skipped("unused demo") {
	case Skipped(reason):
		reason
	default:
		"active"
	}
	fmt.Println("  tuple variant Skipped(99):", skipLabel)

	// nilable value T?, ?? coalescing, ?. null-conditional
	var missing int? = nil
	fmt.Println("  coalesce nil int?:", missing ?? 99)

	// nilable pointer *T? vs strict *T
	strict := newNode("leaf")
	var absent *node? = nil
	fmt.Println("  strict *node:", strict.name)
	fmt.Println("  *node? variable nil:", absent == nil)

	lead := data.EngineeringLead()
	fmt.Println("  strict *Employee lead:", lead.Name)

	unit := data.RootOrgUnit()
	fmt.Printf("  struct fields strict *Employee + nilable *OrgUnit? parent_nil=%v\n",
		unit.Parent == nil)
	fmt.Printf("    unit=%s lead=%s\n", unit.Name, unit.Lead.Name)

	if ghost := data.FindEmployee(999); ghost == nil {
		fmt.Println("  nilable *Employee? lookup: not found")
	}

	// T! result propagation
	v := divide(20, 4)!
	fmt.Println("  T! divide 20/4 =", v)

	// lambda =>
	squares := []int{1, 2, 3, 4}.Select(n => n.Square()).ToList()
	fmt.Println("  int.Square() via =>:", squares)

	return nil
}

func divide(a, b int) int! {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

struct node {
	name string
}

// newNode returns a strict *node (verified non-nil heap pointer).
func newNode(name string) *node {
	return &node{name: name}
}

func demoMatrix() {
	a := matrix.FromRows(
		[]float64{1, 2},
		[]float64{3, 4},
	)
	b := matrix.FromRows(
		[]float64{5, 6},
		[]float64{7, 8},
	)

	sum := a + b
	diff := a - b
	prod := a * b
	neg := -a

	fmt.Println("  A:")
	fmt.Println(indent(a.String()))
	fmt.Println("  A + B:")
	fmt.Println(indent(sum.String()))
	fmt.Println("  A - B:")
	fmt.Println(indent(diff.String()))
	fmt.Println("  A * B:")
	fmt.Println(indent(prod.String()))
	fmt.Println("  -A[0,1] =", neg[0, 1])

	fmt.Println("  A == B:", a == b)
	fmt.Println("  A + B == A + B:", sum == (a + b))
	fmt.Println("  A != B:", a != b)

	m := matrix.New(3, 3)
	m[1, 2] = 5
	fmt.Println("  after m[1,2] = 5:")
	fmt.Println(indent(m.String()))
	fmt.Println("  m[1,2] =", m[1, 2])
	m[0, 0] = 1
	m[2, 1] = 9
	fmt.Println("  after m[0,0]=1, m[2,1]=9:", m[0, 0], m[2, 1])

	ident := matrix.Identity(2)
	a += ident
	fmt.Println("  A after += I, A == original+ I:", a == sum)

	var counter matrix.Counter = 0
	counter++
	fmt.Println("  ++counter =", int(counter))
}

func demoOverloading() {
	fmt.Println("  Format(int):", overload.Format(42))
	fmt.Println("  Format(int64):", overload.Format(int64(9007199254740991)))
	fmt.Println("  Format(float64):", overload.Format(3.14159))
	fmt.Println("  Format(string):", overload.Format("hello", true))
	fmt.Println("  Sum(1):", overload.Sum(1))
	fmt.Println("  Sum(1,2):", overload.Sum(1, 2))
	fmt.Println("  Sum(1,2,3):", overload.Sum(1, 2, 3))
	fmt.Println("  ", overload.Describe("count", 7))
	fmt.Println("  ", overload.Describe("name", "Ada"))
}

func demoExtensions() {
	n := 7
	fmt.Printf("  %d.Square() = %d, IsEven = %v\n", n, n.Square(), n.IsEven())

	line := "the quick brown fox"
	fmt.Printf("  %q WordCount = %d\n", line, line.WordCount())
	fmt.Println("  truncate:", line.Truncate(15))

	ada := person.Person{Name: "Ada Lovelace", Title: "Dr."}
	anon := person.Person{Name: "Anonymous"}
	fmt.Println("  ", ada.Hello())
	fmt.Println("  ", anon.Hello())
	fmt.Println("  ", ada.Greet())
	fmt.Println("  ", ada.Greet("Hey"))
}

func demoLinqCatalog() {
	products := data.Products

	// multi-stage pipeline: filter → group → project → order → take
	topCategories := products
		.Where(p => p.InStock)
		.GroupBy(p => p.Category)
		.Select(g => categorySummary{
			Category:   g.Key,
			Count:      g.Count(),
			AvgPrice:   g.Values().Select(p => p.Price).Average(),
			MaxPrice:   g.Values().Select(p => p.Price).Max(),
			InStockPct: 100.0 * float64(g.Values().Where(p => p.InStock).Count()) / float64(g.Count()),
		})
		.OrderByDescending(s => s.AvgPrice)
		.Take(3)
		.ToList()

	fmt.Println("  Top in-stock categories by average price:")
	for _, row := range topCategories {
		fmt.Printf("    %-12s count=%d avg=$%.2f max=$%.2f\n",
			row.Category, row.Count, row.AvgPrice, row.MaxPrice)
	}

	// SelectMany: explode tags, distinct, order
	hotTags := products
		.Where(p => p.Price >= 100)
		.SelectMany(p => p.Tags)
		.Distinct()
		.OrderBy(t => t)
		.Aggregate((a, b) => a + ", " + b)
	fmt.Println("  Tags on items >= $100:", hotTags)

	// Join products with sales, aggregate revenue proxy
	revenueByRegion := data.Sales.Join(
		products,
		s => s.ProductID,
		p => p.ID,
		(s, p) => struct {
			Region string
			Amount int
		}{s.Region, s.Units * int(p.Price)},
	)
		.GroupBy(x => x.Region)
		.Select(g => struct {
			Region string
			Total  int
		}{g.Key, g.Values().Select(x => x.Amount).Sum()})
		.OrderByDescending(x => x.Total)
		.ToList()

	fmt.Println("  Revenue proxy by region:")
	for _, row := range revenueByRegion {
		fmt.Printf("    %-5s $%d\n", row.Region, row.Total)
	}

	// Zip + Where + First
	pairs := products
		.Where(p => p.InStock)
		.OrderBy(p => p.Price)
		.Zip(
			products.OrderByDescending(p => p.Price).Where(p => p.InStock),
			(cheap, pricey) => fmt.Sprintf("$%.0f vs $%.0f", cheap.Price, pricey.Price),
		)
		.Take(3)
		.ToList()
	fmt.Println("  Cheapest vs priciest pairs:", strings.Join(pairs, " | "))
}

func demoLinqEmployees() {
	employees := data.Employees
	budgets := data.DepartmentBudgets()

	// Lookup managers by id
	managers := employees.ToLookup(e => e.ID, e => e.Name)

	// Group by department with salary stats
	deptStats := employees
		.GroupBy(e => e.Department)
		.Select(g => fmt.Sprintf("%s: %d people, avg $%d, budget $%d, headroom $%d",
			g.Key,
			g.Count(),
			int(g.Values().Select(e => e.Salary).Average()),
			budgets[g.Key] ?? 0,
			(budgets[g.Key] ?? 0) - int(g.Values().Select(e => e.Salary).Sum()),
		))
		.OrderBy(s => s)
		.ToList()

	fmt.Println("  Department rollups:")
	for _, line := range deptStats {
		fmt.Println("   ", line)
	}

	// Employees with managers — optional int? ManagerID
	reports := employees
		.Where(e => e.ManagerID != nil)
		.Select(e => fmt.Sprintf("%s → manager %s",
			e.Name,
			managers.Get(e.ManagerID ?? 0)[0],
		))
		.OrderBy(s => s)
		.ToList()

	fmt.Println("  Reporting lines:")
	for _, line := range reports {
		fmt.Println("   ", line)
	}

	// Nested query: departments where avg salary exceeds 170k
	eliteDepts := employees
		.GroupBy(e => e.Department)
		.Where(g => g.Values().Select(e => e.Salary).Average() > 170000)
		.Select(g => g.Key)
		.ToList()
	fmt.Println("  High-salary departments:", strings.Join(eliteDepts, ", "))
}

func demoSqlite() int! {
	conn := db.Open()!
	defer conn.Close()

	seeded := db.Seed(conn)!
	fmt.Printf("  Seeded %d books\n", seeded)

	sciFi := db.QueryBooks(conn, db.QueryByGenre("Sci-Fi"))!
	fmt.Println("  Sci-Fi books (by rating):")
	for _, b := range sciFi {
		status := if b.InPrint { "in print" } else { "out of print" }
		fmt.Printf("    [%.1f] %s — %s (%s)\n", b.Rating, b.Title, b.Author, status)
	}

	top := db.QueryBooks(conn, db.QueryTopRated(3))!
	checkouts := db.FetchCheckouts(conn)!

	// LINQ on sqlite results: join books with checkouts
	topIDs := top.Select(b => b.ID).ToList()
	readerStats := checkouts
		.Where(c => topIDs.Contains(c.BookID))
		.GroupBy(c => c.Reader)
		.Select(g => readerStat{
			Reader:    g.Key,
			TotalDays: g.Values().Select(c => c.Days).Sum(),
			BookCount: g.Count(),
		})
		.OrderByDescending(r => r.TotalDays)
		.ToList()

	fmt.Println("  Top-rated book checkout stats:")
	for _, row := range readerStats {
		fmt.Printf("    %s: %d books, %d total days\n", row.Reader, row.BookCount, row.TotalDays)
	}

	avgPages := db.QueryBooks(conn, db.QueryAll())!.Select(b => b.Pages).Average()
	fmt.Printf("  Average pages (all books): %.0f\n", avgPages)
	return 0
}

func demoDataStructures() {
	// list[T] — growable sequence with methods
	nums := set.Of(1, 2, 3, 4, 5, 3, 2)
	evenSquares := nums.Values()
		.Where(n => n.IsEven())
		.Select(n => n.Square())
		.OrderByDescending(n => n)
		.ToList()
	fmt.Println("  set → LINQ evens squared:", evenSquares)

	catalog := data.ProductList()
	catalog.Append(data.Product{
		ID: 99, Name: "Demo Widget", Category: "Electronics",
		Price: 9.99, Tags: []string{"demo"}, InStock: true,
	})
	fmt.Printf("  list.Len after append: %d\n", catalog.Len())

	// set algebra
	a := set.Of("go", "linq", "sqlite")
	b := set.Of("linq", "matrix", "go")
	fmt.Println("  union:", a.Union(b).Values())
	fmt.Println("  intersect:", a.Intersect(b).Values())
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = "    " + line
	}
	return strings.Join(lines, "\n")
}
