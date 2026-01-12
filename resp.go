package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
)

type Value struct {
	typ     string
	str     string
	num     int
	bulk    string
	array   []Value
	integer int
}

type Resp struct {
	reader *bufio.Reader
}

const (
	STRING  = '+'
	ERROR   = '-'
	INTEGER = ':'
	BULK    = '$'
	ARRAY   = '*'
)

func NewResp(rd io.Reader) *Resp {
	return &Resp{reader: bufio.NewReader(rd)}
}

func (r *Resp) ReadLine() (line []byte, n int, err error) {
	for {
		b, err := r.reader.ReadByte()
		//fmt.Println(string(b))
		if err != nil {
			fmt.Println(err)
			return nil, 0, err
		}
		n += 1
		line = append(line, b)
		//fmt.Printf("byte received: %d ('%c')\n", b, b)
		if len(line) >= 2 && line[len(line)-2] == '\r' {
			break
		}
	}
	//fmt.Println("line: ", line[:len(line)-2], n)

	return line[:len(line)-2], n, nil
}

func (r *Resp) ReadInteger() (x int, n int, err error) {
	line, n, err := r.ReadLine()

	if err != nil {
		return 0, 0, err
	}
	i64, err := strconv.ParseInt(string(line), 10, 64)
	if err != nil {
		return 0, n, err
	}
	//fmt.Println("i64: ", i64, n)
	return int(i64), n, nil
}

func (r *Resp) Read() (Value, error) {
	_type, err := r.reader.ReadByte()
	//fmt.Println(_type)

	if err != nil {
		return Value{}, err
	}

	switch _type {
	case ARRAY:
		return r.readArray()
	case BULK:
		return r.readBulk()
	default:
		fmt.Printf("Unknown type: %v", string(_type))
		return Value{}, nil
	}
}

func (r *Resp) readArray() (Value, error) {
	v := Value{}
	v.typ = "array"

	length, _, err := r.ReadInteger()
	if err != nil {
		return v, err
	}

	v.array = make([]Value, length)
	for i := 0; i < length; i++ {
		val, err := r.Read()
		if err != nil {
			return v, err
		}
		v.array[i] = val
	}
	return v, nil
}

func (r *Resp) readBulk() (Value, error) {
	v := Value{}
	v.typ = "bulk"
	len, _, err := r.ReadInteger()
	if err != nil {
		return v, err
	}
	bulk := make([]byte, len)

	r.reader.Read(bulk)

	v.bulk = string(bulk)

	r.ReadLine()

	//fmt.Println(v)
	return v, nil

}

func (v Value) Marshal() []byte {
	switch v.typ {
	case "array":
		return v.marshalArray()
	case "bulk":
		return v.marshalBulk()
	case "string":
		return v.marshalString()
	case "null":
		return v.marshalNull()
	case "error":
		return v.marshalError()
	case "integer":
		return v.marshalInteger()
	default:
		return []byte{}
	}
}

func (v Value) marshalString() []byte {
	var bytes []byte
	bytes = append(bytes, STRING)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalArray() []byte {
	len := len(v.array)
	var bytes []byte
	bytes = append(bytes, ARRAY)
	bytes = append(bytes, strconv.Itoa(len)...)
	bytes = append(bytes, '\r', '\n')

	for i := 0; i < len; i++ {
		bytes = append(bytes, v.array[i].Marshal()...)
	}

	return bytes
}

func (v Value) marshalBulk() []byte {
	var bytes []byte
	bytes = append(bytes, BULK)
	bytes = append(bytes, strconv.Itoa(len(v.bulk))...)
	bytes = append(bytes, '\r', '\n')
	bytes = append(bytes, v.bulk...)
	bytes = append(bytes, '\r', '\n')

	return bytes
}

func (v Value) marshalInteger() []byte {
	var bytes []byte
	bytes = append(bytes, INTEGER)
	bytes = append(bytes, strconv.Itoa(v.integer)...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalError() []byte {
	var bytes []byte
	bytes = append(bytes, ERROR)
	bytes = append(bytes, v.str...)
	bytes = append(bytes, '\r', '\n')
	return bytes
}

func (v Value) marshalNull() []byte {
	return []byte("$-1\r\n")
}

type Writer struct {
	writer *bufio.Writer
}

func NewWriter(conn net.Conn) *Writer {
	return &Writer{
		writer: bufio.NewWriter(conn),
	}
}

func (w *Writer) Write(v Value) error {
	data := v.Marshal()

	if _, err := w.writer.Write(data); err != nil {
		return err
	}

	return w.writer.Flush()
}
