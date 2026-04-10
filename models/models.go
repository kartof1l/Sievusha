package models

import "time"

type User struct {
    ID        int
    Email     string
    Password  string
    IsAdmin   bool
    CreatedAt time.Time
}

type Category struct {
    ID       int
    Name     string
    OrderNum int
    IsActive bool
}

type Product struct {
    ID          int
    Name        string
    Price       int
    CategoryID  int
    Category    string
    Description string
    FullDesc    string
    ImageURL    string
    IsAvailable bool
    CreatedAt   time.Time
}

type PageContent struct {
    ID      int
    Section string
    Content string
}

type Setting struct {
    ID    int
    Key   string
    Value string
}
