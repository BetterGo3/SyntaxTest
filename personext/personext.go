package personext

import "syntaxexample/person"

func (p person.Person) Hello() string {
	title := p.Title ?? "friend"
	return "Hi " + title + ", my name is " + p.Name
}

func (p person.Person) Greet(prefix string = "Hello") string {
	return prefix + ", " + p.Name
}
