package parser

import (
	"testing"
)

func TestDetectFramework_Express(t *testing.T) {
	content := []byte(`const express = require('express');`)
	p := DetectFramework("app.js", content)
	if p == nil {
		t.Fatal("expected Express parser, got nil")
	}
	if p.Name() != "express" {
		t.Errorf("parser name = %q, want express", p.Name())
	}
}

func TestDetectFramework_Gin(t *testing.T) {
	content := []byte(`import "github.com/gin-gonic/gin"`)
	p := DetectFramework("main.go", content)
	if p == nil {
		t.Fatal("expected Gin parser, got nil")
	}
	if p.Name() != "gin" {
		t.Errorf("parser name = %q, want gin", p.Name())
	}
}

func TestDetectFramework_FastAPI(t *testing.T) {
	content := []byte(`from fastapi import FastAPI`)
	p := DetectFramework("main.py", content)
	if p == nil {
		t.Fatal("expected FastAPI parser, got nil")
	}
	if p.Name() != "fastapi" {
		t.Errorf("parser name = %q, want fastapi", p.Name())
	}
}

func TestDetectFramework_Chi(t *testing.T) {
	content := []byte(`import "github.com/go-chi/chi/v5"`)
	p := DetectFramework("main.go", content)
	if p == nil {
		t.Fatal("expected Chi parser, got nil")
	}
	if p.Name() != "chi" {
		t.Errorf("parser name = %q, want chi", p.Name())
	}
}

func TestDetectFramework_Echo(t *testing.T) {
	content := []byte(`import "github.com/labstack/echo/v4"`)
	p := DetectFramework("main.go", content)
	if p == nil {
		t.Fatal("expected Echo parser, got nil")
	}
	if p.Name() != "echo" {
		t.Errorf("parser name = %q, want echo", p.Name())
	}
}

func TestDetectFramework_Unknown(t *testing.T) {
	content := []byte(`import "net/http"`)
	p := DetectFramework("main.go", content)
	if p != nil {
		t.Errorf("expected nil parser, got %v", p.Name())
	}
}

func TestDetectFramework_WrongExtension(t *testing.T) {
	content := []byte(`const express = require('express');`)
	p := DetectFramework("main.go", content)
	if p != nil {
		t.Errorf("expected nil (wrong extension), got %v", p.Name())
	}
}

func TestDetectFramework_TypeScript(t *testing.T) {
	content := []byte(`import express from 'express';`)
	p := DetectFramework("app.ts", content)
	if p == nil {
		t.Fatal("expected Express parser for .ts, got nil")
	}
}

func TestDetectFramework_MJS(t *testing.T) {
	content := []byte(`import express from 'express';`)
	p := DetectFramework("app.mjs", content)
	if p == nil {
		t.Fatal("expected Express parser for .mjs, got nil")
	}
}

func TestDetectFrameworkByName(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"express", "express"},
		{"gin", "gin"},
		{"fastapi", "fastapi"},
		{"chi", "chi"},
		{"echo", "echo"},
		{"Express", "express"},
		{"unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := DetectFrameworkByName(tt.name)
			if tt.want == "" {
				if p != nil {
					t.Errorf("expected nil, got %v", p.Name())
				}
			} else {
				if p == nil {
					t.Fatalf("expected %q parser, got nil", tt.want)
				}
				if p.Name() != tt.want {
					t.Errorf("name = %q, want %q", p.Name(), tt.want)
				}
			}
		})
	}
}

func TestAllParsers(t *testing.T) {
	parsers := AllParsers()
	if len(parsers) != 5 {
		t.Errorf("expected 5 parsers, got %d", len(parsers))
	}
}

func TestSupportedFrameworks(t *testing.T) {
	fws := SupportedFrameworks()
	if len(fws) != 5 {
		t.Errorf("expected 5 frameworks, got %d", len(fws))
	}
	expected := map[string]bool{
		"express": true,
		"gin":     true,
		"fastapi": true,
		"chi":     true,
		"echo":    true,
	}
	for _, fw := range fws {
		if !expected[fw] {
			t.Errorf("unexpected framework: %q", fw)
		}
	}
}
