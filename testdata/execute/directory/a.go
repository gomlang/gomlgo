package main

var trace string
var answer = seed * 2
var first = record("A")

func record(value string) int { trace += value; return len(trace) }
func init()                   { trace += "a" }
