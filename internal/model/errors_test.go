package model

import "testing"

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		fn  func() *AppError
		exp int
	}{
		{func() *AppError { return BadRequest("c", "m", "f", nil) }, 400},
		{func() *AppError { return Unauthorized("m") }, 401},
		{func() *AppError { return Forbidden("m") }, 403},
		{func() *AppError { return NotFound("item") }, 404},
		{func() *AppError { return Conflict("m", "f") }, 409},
		{func() *AppError { return Unprocessable("m", "f") }, 422},
		{func() *AppError { return Internal() }, 500},
	}
	for _, c := range cases {
		e := c.fn()
		if int(e.Kind) != c.exp {
			t.Fatalf("expected %d, got %d", c.exp, int(e.Kind))
		}
	}
}
