package commands

import (
	"fmt"
	"strings"
)

// flagSet is a small parser that accepts flags before or after positional
// arguments. Value flags are declared per command; every other --name is a
// boolean flag.
type flagSet struct {
	valueFlags  map[string]bool
	valuesMap   map[string][]string
	bools       map[string]bool
	positionals []string
}

func parseFlags(args []string, valueFlags map[string]bool) (*flagSet, error) {
	fs := &flagSet{
		valueFlags: valueFlags,
		valuesMap:  map[string][]string{},
		bools:      map[string]bool{},
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			fs.positionals = append(fs.positionals, args[i+1:]...)
			break
		}
		if arg == "-h" || arg == "--help" {
			fs.bools["help"] = true
			continue
		}
		if strings.HasPrefix(arg, "--") {
			name := strings.TrimPrefix(arg, "--")
			value := ""
			hasValue := false
			if idx := strings.Index(name, "="); idx >= 0 {
				value = name[idx+1:]
				name = name[:idx]
				hasValue = true
			}
			if name == "" {
				return nil, fmt.Errorf("invalid flag: %s", arg)
			}
			if fs.valueFlags[name] {
				if !hasValue {
					if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
						return nil, fmt.Errorf("flag --%s needs a value", name)
					}
					i++
					value = args[i]
				}
				fs.valuesMap[name] = append(fs.valuesMap[name], value)
				continue
			}
			if hasValue {
				parsed, ok := parseBoolValue(value)
				if !ok {
					return nil, fmt.Errorf("flag --%s does not take a value", name)
				}
				fs.bools[name] = parsed
				continue
			}
			fs.bools[name] = true
			continue
		}
		fs.positionals = append(fs.positionals, arg)
	}
	return fs, nil
}

// parseBoolValue accepts the true/false spellings a boolean flag allows.
func parseBoolValue(value string) (bool, bool) {
	switch strings.ToLower(value) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	}
	return false, false
}

func (f *flagSet) value(name string) string {
	if vs := f.valuesMap[name]; len(vs) > 0 {
		return vs[len(vs)-1]
	}
	return ""
}

func (f *flagSet) bool(name string) bool { return f.bools[name] }

func (f *flagSet) positional(i int, name string) (string, error) {
	if i >= len(f.positionals) {
		return "", fmt.Errorf("missing %s", name)
	}
	return f.positionals[i], nil
}
