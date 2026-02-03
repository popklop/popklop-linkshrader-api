package interfaces

type Generator interface {
	GenShort(original string, collision int) string
}
