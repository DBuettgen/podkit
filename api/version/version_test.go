package version

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Version
	}{
		{
			"standard",
			"6.2.1",
			Version{Major: 6, Minor: 2, Patch: 1},
		},
		{
			"prefixed",
			"v6.2.1",
			Version{Major: 6, Minor: 2, Patch: 1},
		},
		{
			"whitespace",
			" 6.2.1 ",
			Version{Major: 6, Minor: 2, Patch: 1},
		},
		{
			"double digit minor",
			"6.10.0",
			Version{Major: 6, Minor: 10},
		},
		{
			"leading zeros",
			"06.02.01",
			Version{Major: 6, Minor: 2, Patch: 1},
		},
		{
			"zero version",
			"0.0.0",
			Version{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if err != nil {
				t.Fatal(err)
			}

			if got != tt.want {
				t.Errorf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []string{
		"",
		"v",
		"invalid",
		"6",
		"6.2",
		"6.2.1.0",
		"6..1",
		"6.2.",
		".2.1",
		"-6.2.1",
		"6.-2.1",
		"+6.2.1",
		"6.2.1-dev",
		"6.2.1+build",
		"6. 2.1",
		"18446744073709551616.0.0",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := Parse(input); err == nil {
				t.Errorf("expected an error for %q", input)
			}
		})
	}
}

func TestString(t *testing.T) {
	v := Version{
		Major: 6,
		Minor: 2,
		Patch: 1,
	}

	if got := v.String(); got != "6.2.1" {
		t.Errorf("String() = %q, want 6.2.1", got)
	}
}

func TestCompare(t *testing.T) {
	tests := []struct {
		name  string
		left  Version
		right Version
		want  int
	}{
		{
			"equal",
			Version{6, 2, 1},
			Version{6, 2, 1},
			0,
		},
		{
			"older major",
			Version{5, 0, 0},
			Version{6, 0, 0},
			-1,
		},
		{
			"newer major",
			Version{6, 0, 0},
			Version{5, 0, 0},
			1,
		},
		{
			"older minor",
			Version{6, 2, 0},
			Version{6, 10, 0},
			-1,
		},
		{
			"newer minor",
			Version{6, 10, 0},
			Version{6, 2, 0},
			1,
		},
		{
			"older patch",
			Version{6, 2, 0},
			Version{6, 2, 1},
			-1,
		},
		{
			"newer patch",
			Version{6, 2, 1},
			Version{6, 2, 0},
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.left.Compare(tt.right); got != tt.want {
				t.Errorf("Compare() = %d, want %d", got, tt.want)
			}
		})
	}
}
