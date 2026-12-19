# Valex overview

Valex lets you write a rule once in Go and reuse it wherever your
program accepts or changes data. The core API works on its own.
Ready-made validators, struct tags and HTTP forms are optional.

## Introduction

A check that protects new records can be easy to overlook when you add
an import or an editor. If each part of the program has its own version
of the rule, a change in one place can leave the others accepting data
they should reject.

The core of Valex is a small programmatic API. You decide what makes a
value valid and express that decision in a Go function. You can pass
the same rule to every part of your program that needs it. A rule can
check a single value or compare fields across a whole record, even when
another package defines the type.

You can ask the rule whether a value is acceptable. You can also give
the rule to Valex to guard a stored value. Every update then goes
through the same check, and a failed update leaves the last accepted
value in place.

## What you can add

Choose each feature independently, according to the work it saves you.

- **Ready-made validators** save you from writing common checks. You
  can call them directly alongside your own rules.
- **Struct tags** let you declare rules beside the fields they govern.
  Valex finds those fields and identifies which ones failed. You can
  supply your own directives or choose them from the catalog.
- **HTTP forms** turn submitted text into Go values. You can pass
  the result to your own function or ask Valex to run tagged checks
  and collect feedback for the person filling in the form.

## Where to go next

- [Quickstart](quick-start.md) protects a working setting using only the core API.
- [Architecture](architecture.md) explains how the optional features fit around the core.
- [Cookbook](cookbook.md) has independent examples of checking a whole record, combining rules, cleaning input and reporting form errors.
- [API reference](reference.md) shows which package and call you need for each task.
