package main

import (
	"database/sql"
	"fmt"
	"math"
)

type User struct {	
	ID   int
	Name string
	Age  int
}


	type Shape interface {
	Area() float64 
	Perimeter() float64 } // Any type with these two methods satisfies Shape 
	type Circle struct { Radius float64 } 
	type Rect struct { Width, Height float64 } 


	func main()  {

		var v any = "hello" // Asserting — panics if wrong 
		// type s := v.(string) fmt.Println(s) // "hello"
		// Safe assertion — comma-ok idiom (never panics)
		s, ok := v.(string)
		if ok { fmt.Println("it's a string:", s) } else { fmt.Println("not a string") }	


			printInfo(Circle{Radius: 5}) // works 
			printInfo(Rect{Width: 3, Height: 4}) // if you comment out the Perimeter method for Rect, you get an error here because Rect no longer satisfies Shape

		var _ Shape = Circle{} // compile-time assertion that Circle satisfies Shape
		var _ Shape = Rect{} // compile-time assertion that Rect satisfies Shape
	}



	// io.Reader — anything you can read bytes from 
	type Reader interface { Read(p []byte) (n int, err error) } 
	// Satisfied by: os.File, 
	// http.Request.Body, bytes.Buffer, 
	// // strings.Reader, gzip.Reader, net.Conn … 
	// // io.Writer — anything you can write bytes to 
	type Writer interface { Write(p []byte) (n int, err error) } 
	// Satisfied by: os.File, http.ResponseWriter, bytes.Buffer, 
	// // os.Stdout, gzip.Writer … 
	// // fmt.Stringer — anything with a string representation 
	type Stringer interface { String() string }



	func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius } 

	func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius } 

	func (r Rect) Area() float64 { return r.Width * r.Height } 

	func (r Rect) Perimeter() float64 { return 2 * (r.Width + r.Height) } // A function that works on ANY Shape 

	func printInfo(s Shape) { 
		fmt.Printf("area=%.2f perim=%.2f\n", s.Area(), s.Perimeter()) 
		} 
	
	
	

		type UserStore interface { 
		GetUser(id int) (User, error) 
		SaveUser(u User) error 
		DeleteUser(id int) error 
		} // Real database implementation 
		
		
		
		 type PostgresStore struct{ db *sql.DB } 
		 func (p PostgresStore) GetUser(id int) (User, error) { 
			 var u User
			 err := p.db.QueryRow("SELECT id, name, age FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Age)
			 if err != nil {
				 return User{}, err
			 }
			 return u, nil
		 } 
		 func (p PostgresStore) SaveUser(u User) error { 
			 _, err := p.db.Exec("INSERT INTO users (id, name, age) VALUES (?, ?, ?)", u.ID, u.Name, u.Age)
			 return err
		 } 
		 func (p PostgresStore) DeleteUser(id int) error { 
			 _, err := p.db.Exec("DELETE FROM users WHERE id = ?", id)
			 return err
		 }