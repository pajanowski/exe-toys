package shared

type Vec2 struct {
	X, Y int
}

type Vec3[T any] struct {
	X T;
	Y T;
	Z T;
}
