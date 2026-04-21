package main

import ( // if you have multiple packages to be imported add them in new lines each.
	"booking-app/helper"
	"fmt"
	"time"
)

var conferenceName = "Go Conference"

const conferenceTickets int = 50

var remainingTickets uint = 50
var bookings = make([]userData, 0) // if we specify the size it is an array, else it is a slice.

type userData struct {
	firstName string
	lastName string
	email string
	numberOfTickets uint
	isOptedInForNewsletter bool
}

func main() {

	greetUsers()

	// %T is used to print the type of the variable mentioned.
	// fmt.Printf("conferenceTickets is %T, remainingTickets is %T, conferenceName is %T\n", conferenceTickets, remainingTickets, conferenceName)

	// %v is generic, it will print any datatype, while %s prints only string related ones.
	// fmt.Printf("Welcome to %v booking application\n", conferenceName)
	// fmt.Println("We have total of", conferenceTickets, "tickets and", remainingTickets, "are still available")
	// fmt.Println("Get your tickets here to attend")

	for {
		firstName, lastName, email, userTickets := getUserInput()
		// isValidName := len(firstName) >= 2 && len(lastName) >= 2
		// isValidEmail := strings.Contains(email, "@")
		// isValidTicketNumber := userTickets > 0 && userTickets <= int(remainingTickets)
		isValidName, isValidEmail, isValidTicketNumber := helper.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)
		if isValidEmail && isValidName && isValidTicketNumber {
			// fmt.Println(userTickets)
			// fmt.Println(&userTickets)
			// fmt.Printf("User %v booked %v tickets.\n", userName, userTickets)

			// remainingTickets -= uint(userTickets)
			// bookings = append(bookings, firstName + " " + lastName)
			// fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
			// fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)
			bookTicket(userTickets, firstName, lastName, email)
			go sendTicket(uint(userTickets), firstName, lastName, email)
			/*
				Slice is an abstraction of an array, slices are more flexible and powerful.
				variable-length or get an sub-array of its own
				slices are also index based and have a size , but is resized when needed.
			*/

			// fmt.Printf("The whole slice %v\n", bookings)
			// fmt.Printf("The first value: %v\n", bookings[0])
			// fmt.Printf("Slice type: %T\n", bookings)
			// fmt.Printf("Slice length: %v\n", len(bookings))

			// fmt.Println("")
			// firstNames := []string{}
			// for _, booking := range bookings {
			// 	var names = strings.Fields(booking) // Fields function would split the strings according to whitespaces.
			// 	var firstName = names[0]
			// 	firstNames = append(firstNames, firstName)
			// }
			firstNames := getFirstNames()
			fmt.Printf("The first names of bookings are : %v\n\n", firstNames)

			var noTicketsRemaining bool = remainingTickets == 0

			if noTicketsRemaining {
				// end the program
				fmt.Println("Our conference is booked out, come back next year.")
				break
			}
		} else {
			if !isValidName {
				fmt.Println("first name or last name you entered is too short")
			}
			if !isValidEmail {
				fmt.Println("email address you entered doesn't contain @ sign")
			}
			if !isValidTicketNumber {
				fmt.Println("number of tickets you entered is invalid")
			}
			continue
		}
	}

	// city := "London"

	// switch(city){
	// 	case "New York":
	// 		// execute code for booking new york conference tickets
	// 	case "Singapore":
	// 		// execute code for booking singapore conference tickets
	// 	case "London", "Berlin":
	// 		// same code for London and Berlin
	// 	case "Mexico city":
	// 		// some code here
	// 	case "Hong Kong":
	// 		// some code here
	// 	default:
	// 		fmt.Println("No Valid City selected")
	// }
}

func greetUsers() {
	fmt.Printf("Welcome to %v booking application\n", conferenceName)
	fmt.Println("We have total of", conferenceTickets, "tickets and", remainingTickets, "are still available")
	fmt.Println("Get your tickets here to attend")
}

func getFirstNames() []string {
	firstNames := []string{}
	for _, booking := range bookings {
		// var names = strings.Fields(booking) // Fields function would split the strings according to whitespaces.
		var firstName = booking.firstName
		firstNames = append(firstNames, firstName)
	}
	return firstNames
}

func getUserInput() (string, string, string, int) {
	var firstName string
	var lastName string
	var email string
	var userTickets int

	fmt.Println("Enter your first name: ")
	// Scan function is used to take user input.
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name: ")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address: ")
	fmt.Scan(&email)

	fmt.Println("Enter number of tickets: ")
	fmt.Scan(&userTickets)

	return firstName, lastName, email, userTickets
}

func bookTicket(userTickets int, firstName string, lastName string, email string) {
	remainingTickets -= uint(userTickets)

	// create a map for a user
	// var userData = make(map[string]string) // make function is used to create an empty map
	var userData = userData {
		firstName: firstName,
		lastName: lastName,
		email: email,
		numberOfTickets: uint(userTickets),
		isOptedInForNewsletter: false,
	}
	// userData.firstName = firstName
	// userData["lastName"] = lastName
	// userData["email"] = email
	// userData["numberOfTickets"] = strconv.FormatUint(uint64(userTickets), 10)
	bookings = append(bookings, userData)

	fmt.Printf("List of bookings is %v", bookings)
	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)
}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	var ticket = fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Println("#############")
	fmt.Printf("Sending Ticket : \n %v \nto email address %v\n", ticket, email)
	fmt.Println("#############")
}