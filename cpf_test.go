package main_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var program string

var dottedShape = regexp.MustCompile(`^[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}$`)

var malformed = []string{
	"",
	"1",
	"123",
	"1234567890",
	"123456789012",
	"111111111112",
	"1234567890a",
	"123.456.789",
	"123.456.78a",
	"123.456.789-0",
	"123.456.789-099",
	"123.456.78-09",
	"123-456-789.09",
	"123.456.789.09",
	"12.345.678-909",
	"123456789-09",
	"123.45678909",
	" 12345678909",
	"12345678909 ",
	"123.456.789-0é",
}

func TestMain(tests *testing.M) {
	folder, err := os.MkdirTemp("", "cpf-test")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	program = filepath.Join(folder, "cpf")
	if runtime.GOOS == "windows" {
		program += ".exe"
	}
	output, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput()
	if err != nil {
		fmt.Printf("go build failed:\n%s", output)
		os.RemoveAll(folder)
		os.Exit(1)
	}
	result := tests.Run()
	os.RemoveAll(folder)
	os.Exit(result)
}

func TestCheckDigits(t *testing.T) {
	t.Parallel()
	requireExitStatus(t)
	expectSuccess(t, "validate", "123.456.789-09")
	expectSuccess(t, "validate", "111.444.777-35")
	for batch := range 10 {
		t.Run(fmt.Sprint("batch ", batch+1), func(t *testing.T) {
			t.Parallel()
			for range 100 {
				digits := withCheckDigits(randomBase())
				wrong := slices.Clone(digits)
				wrong[10] = (wrong[10] + 1 + rand.IntN(9)) % 10
				if rand.IntN(2) == 0 {
					expectSuccess(t, "validate", bare(digits))
					expectFailure(t, "validate", dotted(wrong))
				} else {
					expectSuccess(t, "validate", dotted(digits))
					expectFailure(t, "validate", bare(wrong))
				}
			}
		})
	}
}

func TestValidateNeverCrashes(t *testing.T) {
	t.Parallel()
	for _, input := range malformed {
		run(t, "validate", input)
	}
	characters := []rune("0123456789.- aé")
	for batch := range 10 {
		t.Run(fmt.Sprint("batch ", batch+1), func(t *testing.T) {
			t.Parallel()
			for range 100 {
				var builder strings.Builder
				for range rand.IntN(16) {
					builder.WriteRune(characters[rand.IntN(len(characters))])
				}
				run(t, "validate", builder.String())
			}
		})
	}
}

func TestValidateRejects(t *testing.T) {
	t.Parallel()
	requireExitStatus(t)
	invalidOutput, _ := run(t, "validate", "111.444.777-36")
	for value := range 10 {
		digits := withCheckDigits(slices.Repeat([]int{value}, 9))
		expectFailure(t, "validate", bare(digits))
		expectFailure(t, "validate", dotted(digits))
	}
	for _, input := range malformed {
		t.Run(describe("validate", input), func(t *testing.T) {
			output := expectFailure(t, "validate", input)
			if output == invalidOutput {
				t.Fatalf("%s printed the same as a wrong check digit (cpf validate 111.444.777-36), so malformed and invalid look alike:\n%s", describe("validate", input), output)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	t.Parallel()
	numbers := make([]string, 1000)
	generated := t.Run("1,000 numbers", func(t *testing.T) {
		for batch := range 10 {
			t.Run(fmt.Sprint("batch ", batch+1), func(t *testing.T) {
				t.Parallel()
				for index := batch * 100; index < batch*100+100; index++ {
					output := expectSuccess(t, "generate")
					number := strings.TrimSpace(output)
					if !dottedShape.MatchString(number) {
						t.Fatalf("cpf generate printed %q, want one line shaped 000.000.000-00", output)
					}
					digits := strings.ReplaceAll(strings.ReplaceAll(number, ".", ""), "-", "")
					if bare(withCheckDigits(digitsOf(digits[:9]))) != digits {
						t.Fatalf("cpf generate printed %s, and its check digits are wrong", number)
					}
					numbers[index] = digits
				}
			})
		}
	})
	if !generated {
		return
	}
	var seen [9]string
	for _, digits := range numbers {
		for position := range seen {
			if !strings.Contains(seen[position], digits[position:position+1]) {
				seen[position] += digits[position : position+1]
			}
		}
	}
	for position, digits := range seen {
		if len(digits) < 10 {
			t.Errorf("in 1,000 numbers, base digit %d was only ever one of %q", position+1, digits)
		}
	}
}

func TestCommandLine(t *testing.T) {
	t.Parallel()
	succeeds := [][]string{
		{"generate"},
		{"validate", "123.456.789-09"},
		{"validate", "12345678909"},
	}
	for _, arguments := range succeeds {
		t.Run(describe(arguments...), func(t *testing.T) {
			expectSuccess(t, arguments...)
		})
	}
	fails := [][]string{
		{"validate", "111.444.777-36"},
		{"validate", "000.000.000-00"},
		{"validate", "123"},
	}
	for _, arguments := range fails {
		t.Run(describe(arguments...), func(t *testing.T) {
			expectFailure(t, arguments...)
		})
	}
	wrongUsage := [][]string{
		{},
		{"foo"},
		{"validate"},
		{"validate", "123.456.789-09", "extra"},
		{"generate", "extra"},
	}
	for _, arguments := range wrongUsage {
		t.Run(describe(arguments...), func(t *testing.T) {
			output, code := run(t, arguments...)
			if code == 0 {
				t.Errorf("%s exited 0, want non-zero", describe(arguments...))
			}
			if !hasUsageLine(output) {
				t.Errorf("%s printed no usage line (one line naming both generate and validate)", describe(arguments...))
			}
			if t.Failed() {
				t.Logf("It printed:\n%s", output)
			}
		})
	}
}

func run(t *testing.T, arguments ...string) (string, int) {
	t.Helper()
	command := exec.Command(program, arguments...)
	output, err := command.CombinedOutput()
	if command.ProcessState == nil {
		t.Fatalf("could not start the program: %v", err)
	}
	text := string(output)
	if strings.Contains(text, "panic:") {
		t.Fatalf("%s crashed:\n%s", describe(arguments...), text)
	}
	return text, command.ProcessState.ExitCode()
}

func expectSuccess(t *testing.T, arguments ...string) string {
	t.Helper()
	output, code := run(t, arguments...)
	if code != 0 {
		t.Fatalf("%s exited %d, want 0. It printed:\n%s", describe(arguments...), code, output)
	}
	return output
}

func expectFailure(t *testing.T, arguments ...string) string {
	t.Helper()
	output, code := run(t, arguments...)
	if code == 0 {
		t.Fatalf("%s exited 0, want non-zero. It printed:\n%s", describe(arguments...), output)
	}
	return output
}

func requireExitStatus(t *testing.T) {
	t.Helper()
	if _, code := run(t, "validate", "111.444.777-36"); code == 0 {
		t.Skip("cpf validate 111.444.777-36 exits 0, so the exit status can't tell valid from invalid yet. Fix TestCommandLine first.")
	}
}

func describe(arguments ...string) string {
	words := []string{"cpf"}
	for _, argument := range arguments {
		if argument == "" || strings.Contains(argument, " ") {
			argument = strconv.Quote(argument)
		}
		words = append(words, argument)
	}
	return strings.Join(words, " ")
}

func hasUsageLine(output string) bool {
	for line := range strings.Lines(strings.ToLower(output)) {
		if strings.Contains(line, "generate") && strings.Contains(line, "validate") {
			return true
		}
	}
	return false
}

func withCheckDigits(base []int) []int {
	digits := slices.Clone(base)
	for range 2 {
		weight := len(digits) + 1
		sum := 0
		for _, value := range digits {
			sum += value * weight
			weight--
		}
		check := 0
		if remainder := sum % 11; remainder > 1 {
			check = 11 - remainder
		}
		digits = append(digits, check)
	}
	return digits
}

func randomBase() []int {
	for {
		base := make([]int, 9)
		for index := range base {
			base[index] = rand.IntN(10)
		}
		if slices.Max(base) != slices.Min(base) {
			return base
		}
	}
}

func bare(digits []int) string {
	var builder strings.Builder
	for _, value := range digits {
		builder.WriteString(strconv.Itoa(value))
	}
	return builder.String()
}

func digitsOf(text string) []int {
	var digits []int
	for index := range len(text) {
		value, _ := strconv.Atoi(text[index : index+1])
		digits = append(digits, value)
	}
	return digits
}

func dotted(digits []int) string {
	text := bare(digits)
	return text[0:3] + "." + text[3:6] + "." + text[6:9] + "-" + text[9:11]
}
