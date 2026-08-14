package bar

import _ "embed"

//go:embed main.swift
var SwiftSource []byte
