package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// for zerolog logger
type contextKey string

type URMState struct {
	Registers []int // current register values
	PC        int   // program counter
}

// TODO: replace Reg1, Reg2 and Label with array?
// primitive instruction
type Instruction struct {
	Op    string // primitive label, so S, P, Z, C, J
	Reg1  int
	Reg2  int
	Label int // target line for jumps
}

// request payload from frontend
type RunRequest struct {
	Code        string            `json:"code"`
	Functions   map[string]string `json:"functions"` // Name -> Body
	MaxSteps    int               `json:"maxSteps"`
	InitRegs    map[int]int       `json:"initRegs"`
	InitOpIndex int               `json:"initOpIndex"`
}

// response payload
type RunResponse struct {
	Result     int      `json:"result"` // Value in R0
	Registers  []int    `json:"registers"`
	StepsTaken int      `json:"stepsTaken"`
	Logs       []string `json:"logs"`
	Error      string   `json:"error,omitempty"`
}

type LibraryEntry struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type LibraryResponse struct {
	Data  []LibraryEntry `json:"data"`
	Count int            `json:"count"`
}

// regex for parsing basic instructions: S(1), C(1,2), J(1,2,3)
var basicOperationRegex = regexp.MustCompile(`([spztjSPZTJ])\s*\(\s*(\d+)(?:,\s*(\d+))?(?:,\s*(\d+))?\s*\)`)

// regex for function calls: MYFUNC(0, 1)
var funcRegex = regexp.MustCompile(`([A-Z_][A-Z0-9_]*)\s*\(([^)]*)\)`)

const loggerKey contextKey = "logger"

var library = []LibraryEntry{
	LibraryEntry{
		Name: "Add",
		Code: `J(2, 3, 4)
		S(1)
		S(3)
		J(1, 1, 0)
		T(1, 0)`,
	},
	LibraryEntry{
		Name: "Subtract",
		Code: "gowno",
	},
}

// translates saved functions into primitives
func ParseAndExpand(source string, userFuncs map[string]string) ([]Instruction, error) {
	var program []Instruction
	lines := strings.SplitSeq(source, "\n")

	for line := range lines {
		line = strings.TrimSpace(line)

		// ignore commented lines
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// try to match standard operations
		if matches := basicOperationRegex.FindStringSubmatch(line); matches != nil {
			inst, err := parseStandardOp(matches)
			if err != nil {
				return nil, err
			}
			program = append(program, inst)
			continue
		}

		// try to match User Function Calls
		if matches := funcRegex.FindStringSubmatch(line); matches != nil {
			funcName := matches[1]
			argsStr := matches[2]

			body, exists := userFuncs[funcName]
			if !exists {
				return nil, fmt.Errorf("undefined function: %s", funcName)
			}

			// parse arguments provided in the call (e.g., "0, 1")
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
				if (subInst.Op == "T" || subInst.Op == "J") && subInst.Reg2 < len(callArgs) {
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

// convert regex result into Instruction type object
func parseStandardOp(matches []string) (Instruction, error) {
	op := strings.ToUpper(matches[1])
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

// main execution function
func Execute(ctx context.Context, program []Instruction, maxSteps int, initIndex int, initRegs map[int]int) (int, []int, int, []string, error) {
	logger := zerolog.Ctx(ctx)

	regs := make([]int, 20) // start with 20 registers, grow as needed
	pc := 0
	steps := 0
	var logs []string

	logger.Debug().Int("maxSteps", maxSteps).Msg("")
	logger.Debug().Int("initialIndex", initIndex).Msg("")

	// dynamically controls the register array
	ensureCap := func(idx int) {
		if idx >= len(regs) {
			// Grow to at least idx + 1, or double current size (whichever is bigger)
			reqCap := idx + 1
			newCap := max(reqCap, len(regs)*2)
			newRegs := make([]int, newCap)
			copy(newRegs, regs)
			regs = newRegs
		}
	}

	// apply initial index values
	for idx, val := range initRegs {
		ensureCap(idx)
		regs[idx] = val
	}

	for pc < len(program) {
		if steps >= maxSteps {
			logger.Error().Msg("step limit exceeded")
			return 0, nil, steps, logs, fmt.Errorf("step limit (%d) exceeded", maxSteps)
		}

		inst := program[pc]
		ensureCap(inst.Reg1)
		ensureCap(inst.Reg2)

		logger.Debug().Msgf("Step %d: %s(%d, %d) PC:%d", steps, inst.Op, inst.Reg1, inst.Reg2, pc)

		switch inst.Op {
		case "S":
			regs[inst.Reg1]++
			pc++
		case "P":
			regs[inst.Reg1]--
			pc++
		case "Z":
			regs[inst.Reg1] = 0
			pc++
		case "T":
			regs[inst.Reg2] = regs[inst.Reg1]
			pc++
		case "J":
			if regs[inst.Reg1] == regs[inst.Reg2] {
				pc = inst.Label - initIndex
			} else {
				pc++
			}
		}
		steps++
	}

	return regs[0], regs, steps, logs, nil
}

// main http runHandler
func runHandler(w http.ResponseWriter, r *http.Request) {
	logger := zerolog.Ctx(r.Context())

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		return
	}

	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Debug().Msg(err.Error())
		http.Error(w, err.Error(), 400)
		return
	}

	program, err := ParseAndExpand(req.Code, req.Functions)
	if err != nil {
		logger.Debug().Msg(err.Error())
		json.NewEncoder(w).Encode(RunResponse{Error: err.Error()})
		return
	}

	// pass InitRegs to Execute
	res, finalRegs, stepsTaken, logs, err := Execute(r.Context(), program, req.MaxSteps, req.InitOpIndex, req.InitRegs)

	resp := RunResponse{
		Result:     res,
		Registers:  finalRegs,
		StepsTaken: stepsTaken,
		Logs:       logs,
	}
	if err != nil {
		logger.Debug().Msg(err.Error())
		resp.Error = err.Error()
	}

	json.NewEncoder(w).Encode(resp)
}

func libraryHandler(w http.ResponseWriter, r *http.Request) {
	logger := zerolog.Ctx(r.Context())

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		logger.Warn().Str("method", r.Method).Msg("Method not allowed")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	resp := LibraryResponse{
		Data:  library,
		Count: len(library),
	}

	logger.Info().Int("count", len(library)).Msg("Library entries retrieved")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// injects logger into request context
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger := log.With().
			// Str("method", r.Method).
			// Str("path", r.URL.Path).
			// Str("remote_addr", r.RemoteAddr).
			Logger()

		// inject into context
		ctx := logger.WithContext(r.Context())
		next(w, r.WithContext(ctx))
	}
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
	// setup logger
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "2006-01-02 15:04:05",
		FormatLevel: func(i any) string {
			return strings.ToUpper(fmt.Sprintf("%s", i))
		},
	}
	log.Logger = zerolog.New(output).With().Timestamp().Logger()

	// setup routes
	http.Handle("/", http.FileServer(http.Dir("../html/")))
	http.HandleFunc("/api/run", loggingMiddleware(runHandler))
	http.HandleFunc("/api/library", loggingMiddleware(libraryHandler))

	// port to run frontend on
	port := ":8080"
	address := "http://localhost" + port

	log.Info().Msg("URM Simulator")
	log.Info().Msg("Starting at " + address)

	// open URL in default browser
	openBrowser(address)

	// serve frontend
	log.Fatal().Err(http.ListenAndServe(port, nil)).Msg("server exited")
}
