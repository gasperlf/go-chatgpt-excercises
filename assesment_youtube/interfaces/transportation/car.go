package transportation

type Car interface {
	Drive()
}

type Tesla struct{}

func (t Tesla) Drive() {
	println("Driving a Tesla")
}

func mainExample() {
	t := Tesla{}
	DriveCar(t)
}

func DriveCar(c Car) {
	c.Drive()
}
