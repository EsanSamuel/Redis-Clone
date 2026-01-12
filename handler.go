package main

import (
	"strings"
	"sync"
)

var Handlers = map[string]func([]Value) Value{
	"PING": ping,
	"SET":  set,
	"GET":  get,
	"HSET": hset,
	//"COMMAND": command,
	"HELLO":   hello,
	"CLIENT":  client,
	"HGET":    hget,
	"HGETALL": hgetall,
}
var SETs = map[string]string{}
var SETsMu = sync.RWMutex{}
var HSETs = map[string]map[string]string{}
var HSETsMu = sync.RWMutex{}

func command(args []Value) Value {
	return Value{
		typ: "array",
		array: []Value{
			{
				typ: "array",
				array: []Value{
					{typ: "bulk", bulk: "ping"},
					{typ: "integer", integer: 1},
					{typ: "array", array: []Value{}},
					{typ: "integer", integer: 0},
					{typ: "integer", integer: 0},
					{typ: "integer", integer: 0},
				},
			},
		},
	}
}

func hello(args []Value) Value {
	return Value{
		typ: "array",
		array: []Value{
			{typ: "bulk", bulk: "server"},
			{typ: "bulk", bulk: "redis"},
			{typ: "bulk", bulk: "version"},
			{typ: "bulk", bulk: "7.0.0"},
			{typ: "bulk", bulk: "proto"},
			{typ: "bulk", bulk: "2"},
		},
	}
}

func client(args []Value) Value {
	if len(args) > 0 && strings.ToUpper(args[0].bulk) == "SETINFO" {
		return Value{typ: "string", str: "OK"}
	}
	return Value{typ: "string", str: "OK"}
}

func ping(args []Value) Value {
	if len(args) == 0 {
		return Value{typ: "string", str: "PONG"}
	}
	return Value{typ: "string", str: args[0].bulk}
}

func set(args []Value) Value {
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'set' command"}
	}

	key := args[0].bulk
	value := args[1].bulk

	SETsMu.Lock()
	SETs[key] = value
	SETsMu.Unlock()

	return Value{typ: "string", str: "OK"}
}

func get(args []Value) Value {
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'get' command"}
	}
	key := args[0].bulk
	SETsMu.RLock()
	value, ok := SETs[key]
	SETsMu.RUnlock()

	if !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}
}

func hset(args []Value) Value {
	if len(args) != 3 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hset' command"}
	}

	hash := args[0].bulk
	key := args[1].bulk
	value := args[2].bulk

	HSETsMu.Lock()

	if _, ok := HSETs[hash]; !ok {
		HSETs[hash] = map[string]string{}
	}
	HSETs[hash][key] = value
	HSETsMu.Unlock()

	return Value{typ: "string", str: "OK"}
}

func hget(args []Value) Value {
	if len(args) != 2 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hget' command"}
	}

	hash := args[0].bulk
	key := args[1].bulk

	HSETsMu.RLock()
	value, ok := HSETs[hash][key]
	HSETsMu.RUnlock()

	if !ok {
		return Value{typ: "null"}
	}

	return Value{typ: "bulk", bulk: value}

}

func hgetall(args []Value) Value {
	if len(args) != 1 {
		return Value{typ: "error", str: "ERR wrong number of arguments for 'hgetall' command"}
	}

	hash := args[0].bulk

	HSETsMu.RLock()
	value, ok := HSETs[hash]
	HSETsMu.RUnlock()

	if !ok {

		return Value{typ: "array", array: []Value{}}
	}

	values := []Value{}
	for k, v := range value {
		values = append(values, Value{typ: "bulk", bulk: k})
		values = append(values, Value{typ: "bulk", bulk: v})
	}

	return Value{typ: "array", array: values}
}
