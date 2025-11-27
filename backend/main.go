package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

type URMState struct {
	Registers []int
	PC        int // Program Counter
}

type Instruction struct {
	Op    string // S, Z, C, J
	Reg1  int
	Reg2  int
	Label int // Target line for Jumps
}

// request payload from frontend
type RunRequest struct {
	Code                  string            `json:"code"`
	Functions             map[string]string `json:"functions"` // Name -> Body
	MaxSteps              int               `json:"maxSteps"`
	InitialOperationIndex int               `json:"initialOperationIndex"`
}

// response payload
type RunResponse struct {
	Result    int      `json:"result"` // Value in R0
	Registers []int    `json:"registers"`
	Logs      []string `json:"logs"`
	Error     string   `json:"error,omitempty"`
}

// regex for parsing basic instructions: S(1), C(1,2), J(1,2,3)
var basicOperationRegex = regexp.MustCompile(`([SZCJ])\s*\(\s*(\d+)(?:,\s*(\d+))?(?:,\s*(\d+))?\s*\)`)

// regex for function calls: MYFUNC(0, 1)
var funcRegex = regexp.MustCompile(`([A-Z_][A-Z0-9_]*)\s*\(([^)]*)\)`)

func ParseAndExpand(source string, userFuncs map[string]string) ([]Instruction, error) {
	var program []Instruction
	lines := strings.Split(source, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// 1. Try to match standard operations
		if matches := basicOperationRegex.FindStringSubmatch(line); matches != nil {
			inst, err := parseStandardOp(matches)
			if err != nil {
				return nil, err
			}
			program = append(program, inst)
			continue
		}

		// 2. Try to match User Function Calls
		if matches := funcRegex.FindStringSubmatch(line); matches != nil {
			funcName := matches[1]
			argsStr := matches[2]

			body, exists := userFuncs[funcName]
			if !exists {
				return nil, fmt.Errorf("undefined function: %s", funcName)
			}

			// Parse arguments provided in the call (e.g., "0, 1")
			var callArgs []int
			if len(strings.TrimSpace(argsStr)) > 0 {
				parts := strings.Split(argsStr, ",")
				for _, p := range parts {
					val, _ := strconv.Atoi(strings.TrimSpace(p))
					callArgs = append(callArgs, val)
				}
			}

			// EXPANSION: Parse the function body and remap registers
			// Note: This is a simplified expansion. It assumes the function definition
			// uses registers 0, 1, 2... in order matching the call arguments.
			funcInsts, err := ParseAndExpand(body, userFuncs) // Recursive expansion
			if err != nil {
				return nil, err
			}

			// Apply Register Mapping
			// If call is ADD(5, 6) and def has S(0) and S(1), map 0->5, 1->6
			for _, subInst := range funcInsts {
				// Map Reg1
				if subInst.Reg1 < len(callArgs) {
					subInst.Reg1 = callArgs[subInst.Reg1]
				}
				// Map Reg2 (for Copy and Jump)
				if (subInst.Op == "C" || subInst.Op == "J") && subInst.Reg2 < len(callArgs) {
					subInst.Reg2 = callArgs[subInst.Reg2]
				}
				// Note: Jumps inside macros are dangerous in this MWE as they are absolute.
				// A real linker would be needed to offset them.
				// We append the modified instruction.
				program = append(program, subInst)
			}
			continue
		}

		return nil, fmt.Errorf("syntax error: %s", line)
	}

	return program, nil
}

func parseStandardOp(matches []string) (Instruction, error) {
	op := matches[1]
	r1, _ := strconv.Atoi(matches[2])
	r2 := 0
	lbl := 0

	if matches[3] != "" {
		r2, _ = strconv.Atoi(matches[3])
	}
	if matches[4] != "" {
		lbl, _ = strconv.Atoi(matches[4])
	}

	return Instruction{Op: op, Reg1: r1, Reg2: r2, Label: lbl}, nil
}

// --- Execution Engine ---

func Execute(program []Instruction, maxSteps int, initialIndex int) (int, []int, []string, error) {
	regs := make([]int, 20) // Start with 20 registers, grow as needed
	pc := 0
	steps := 0
	var logs []string

	// Dynamically controls the register array
	ensureCap := func(idx int) {
		if idx >= len(regs) {
			newRegs := make([]int, idx*2)
			copy(newRegs, regs)
			regs = newRegs
		}
	}

	for pc < len(program) {
		if steps >= maxSteps {
			return 0, nil, logs, fmt.Errorf("step limit (%d) exceeded", maxSteps)
		}

		inst := program[pc]
		// log step (optional, can be verbose)
		// logs = append(logs, fmt.Sprintf("Step %d: %s(%d, %d) PC:%d", steps, inst.Op, inst.Reg1, inst.Reg2, pc))

		ensureCap(inst.Reg1)
		ensureCap(inst.Reg2)

		switch inst.Op {
		case "S": // Successor
			regs[inst.Reg1]++
			pc++
		case "Z": // Zero
			regs[inst.Reg1] = 0
			pc++
		case "C": // Copy
			regs[inst.Reg2] = regs[inst.Reg1]
			pc++
		case "J": // Jump
			if regs[inst.Reg1] == regs[inst.Reg2] {
				// URM is usually 1-indexed for lines, our slice is 0-indexed.
				// Assuming user types 1-based labels.
				pc = inst.Label - 1
			} else {
				pc++
			}
		}
		steps++
	}

	return regs[0], regs, logs, nil
}

// --- HTTP Handlers ---

func runHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		return
	}

	var req RunRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	// parse
	program, err := ParseAndExpand(req.Code, req.Functions)
	if err != nil {
		json.NewEncoder(w).Encode(RunResponse{Error: err.Error()})
		return
	}

	// execute
	res, finalRegs, logs, err := Execute(program, req.MaxSteps, req.InitialOperationIndex)
	resp := RunResponse{
		Result:    res,
		Registers: finalRegs,
		Logs:      logs,
	}
	if err != nil {
		resp.Error = err.Error()
	}

	json.NewEncoder(w).Encode(resp)
}

// opens URL in default browser
func openBrowser(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default: // Linux, FreeBSD, etc.
		cmd = "xdg-open"
		args = []string{url}
	}

	return exec.Command(cmd, args...).Start()
}

func main() {
	// setup frontend
	http.Handle("/", http.FileServer(http.Dir(".")))
	http.HandleFunc("/api/run", runHandler)

	// port to run frontend on
	port := ":8080"
	address := "http://localhost" + port

	fmt.Println("URM Simulator")
	fmt.Println("Starting at", address)

	// open URL in default browser
	openBrowser(address)
	log.Fatal(http.ListenAndServe(port, nil))
}
