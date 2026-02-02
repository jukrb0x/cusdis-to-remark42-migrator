@echo off
echo Building Cusdis to Remark42 Migration Tool...

echo Downloading dependencies...
go mod download

echo Building for Windows...
go build -o cusdis-to-remark42-migrator.exe .

if %errorlevel% equ 0 (
    echo Build successful! Executable: cusdis-to-remark42-migrator.exe
) else (
    echo Build failed!
    exit /b 1
)
