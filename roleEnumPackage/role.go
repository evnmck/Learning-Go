package role

type Role int

const (
	ADMIN Role = iota + 1
	EMPLOYEE
)

// String - Creating common behavior - give the type a String function
func (r Role) String() string {
	return [...]string{"Admin", "Employee"}[r-1]
}

// EnumIndex - Creating common behavior - give the type a EnumIndex function
func (r Role) EnumIndex() int {
	return int(r)
}
