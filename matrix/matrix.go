package matrix

import (
	"fmt"
	"strings"
)

struct Matrix {
	rows, cols int
	data       []float64
}

// New returns a strict *Matrix (always non-nil).
func New(rows, cols int) *Matrix {
	return &Matrix{
		rows: rows,
		cols: cols,
		data: make([]float64, rows*cols),
	}
}

func Identity(n int) *Matrix {
	m := New(n, n)
	for i := range n {
		m[i, i] = 1
	}
	return m
}

func FromRows(rows ...[]float64) *Matrix {
	if len(rows) == 0 {
		return New(0, 0)
	}
	cols := len(rows[0])
	m := New(len(rows), cols)
	for i, row := range rows {
		copy(m.data[i*cols:(i+1)*cols], row)
	}
	return m
}

func (m *Matrix) Rows() int { return m.rows }
func (m *Matrix) Cols() int { return m.cols }

func (m *Matrix) String() string {
	if m.rows == 0 {
		return "[]"
	}
	lines := make([]string, m.rows)
	for i := range m.rows {
		parts := make([]string, m.cols)
		for j := range m.cols {
			parts[j] = fmt.Sprintf("%6.2f", m[i, j])
		}
		lines[i] = strings.Join(parts, " ")
	}
	return strings.Join(lines, "\n")
}

func +(l, r *Matrix) *Matrix {
	if l.rows != r.rows || l.cols != r.cols {
		panic("matrix add: dimension mismatch")
	}
	out := New(l.rows, l.cols)
	for i := range l.data {
		out.data[i] = l.data[i] + r.data[i]
	}
	return out
}

func -(l, r *Matrix) *Matrix {
	if l.rows != r.rows || l.cols != r.cols {
		panic("matrix sub: dimension mismatch")
	}
	out := New(l.rows, l.cols)
	for i := range l.data {
		out.data[i] = l.data[i] - r.data[i]
	}
	return out
}

func *(l, r *Matrix) *Matrix {
	if l.cols != r.rows {
		panic("matrix mul: dimension mismatch")
	}
	out := New(l.rows, r.cols)
	for i := range l.rows {
		for j := range r.cols {
			sum := 0.0
			for k := range l.cols {
				sum += l[i, k] * r[k, j]
			}
			out[i, j] = sum
		}
	}
	return out
}

func -(m *Matrix) *Matrix {
	out := New(m.rows, m.cols)
	for i := range m.data {
		out.data[i] = -m.data[i]
	}
	return out
}

func ==(l, r *Matrix) bool {
	if l.rows != r.rows || l.cols != r.cols {
		return false
	}
	for i := range l.data {
		if l.data[i] != r.data[i] {
			return false
		}
	}
	return true
}

func !=(l, r *Matrix) bool {
	return !(l == r)
}

func [](m *Matrix, i, j int) float64 {
	return m.data[i*m.cols+j]
}

func []=(m *Matrix, i, j int, v float64) {
	m.data[i*m.cols+j] = v
}

type Counter int

func ++(c *Counter) *Counter {
	*c++
	return c
}
