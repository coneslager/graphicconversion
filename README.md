# graphicconversion

A simple Go CLI for converting images.

Output formats: `.png`, `.jpg`/`.jpeg`, `.gif`
Input formats: `.webp`, `.png`, `.jpg`/`.jpeg`, `.gif`

## Single File (Facebook Marketplace)

```cmd
go run .\cmd\graphicconversion -in .\item-photo.webp -out .\item-photo.jpg -quality 92
```

`jpg` is the safest output target for Facebook Marketplace uploads.

## Convert A Whole Directory

```cmd
go run .\cmd\graphicconversion -in-dir "C:\photos\source" -out-dir "C:\photos\converted" -format jpg -quality 92
```

This keeps subfolders and converts every supported image it finds.

## Build

```cmd
go build -o .\bin\graphicconversion.exe .\cmd\graphicconversion
```

## Run Built EXE

```cmd
.\bin\graphicconversion.exe -in-dir "C:\photos\source" -out-dir "C:\photos\converted" -format jpg -quality 92
```

## Test

```cmd
go test ./...
```