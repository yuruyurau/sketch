package util

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func IsPortInUse(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return true
	}
	ln.Close()
	return false
}

func EnsureTemplate(path string) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create directory: %v\n", err)
			return
		}
		var tmpl string
		switch {
		case strings.HasSuffix(strings.ToLower(path), ".mod.js"):
			tmpl = sketchModTemplate
		case strings.HasSuffix(strings.ToLower(path), ".frag"):
			tmpl = fragTemplate
		case strings.HasSuffix(strings.ToLower(path), ".vert"):
			tmpl = vertTemplate
		default:
			tmpl = sketchTemplate
		}
		if err := os.WriteFile(path, []byte(tmpl), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write template: %v\n", err)
		}
	}
}

const sketchTemplate = `p5.disableFriendlyErrors = true;

function setup() {
  createCanvas(400, 400);
}

function draw() {
  background(frameCount % 256);
}`

const sketchModTemplate = `p5.disableFriendlyErrors = true;

const sketch = (p) => {
  p.setup = () => {
    p.createCanvas(400, 400);
  };

  p.draw = () => {
    p.background(p.frameCount % 256);
  };
};

window.p5Instance = new p5(sketch);`

const fragTemplate = `// pixelDensity: 1

vec2 p = (FC.xy * 2.0 - r) / min(r.x, r.y);
o = vec4(0.5 + 0.5 * sin(t + p.x * 8.0), 0.5, 0.5, 1.0);`

const vertTemplate = `// pixelDensity: 1
// background: 30
// p: 3000

float i = float(gl_VertexID);
float n = 3000.0;

float phi = acos(1.0 - 2.0 * (i + 0.5) / n);
float theta = PI * (2.0 + sqrt(5.0)) * i + t;

float r = 180.0;
vec3 pos = vec3(sin(phi) * cos(theta), cos(phi), sin(phi) * sin(theta)) * r;

gl_Position = uProjectionMatrix * uModelViewMatrix * vec4(pos, 1.0);
gl_PointSize = 2.0 ;
outColor = vec4(vec3(0.5+0.5*sin(theta+sin(t*8.+phi*vec3(1, 2, 3)))), 1.0);`

func EvalIntExpr(expr string) (int, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, fmt.Errorf("empty")
	}

	node, err := parser.ParseExpr(expr)
	if err != nil {
		return 0, err
	}

	val, err := evalAST(node)
	if err != nil {
		return 0, err
	}

	if val < 1 || val > math.MaxInt {
		return 0, fmt.Errorf("out of range (must be >= 1)")
	}
	return val, nil
}

func evalAST(node ast.Expr) (int, error) {
	switch n := node.(type) {
	case *ast.BasicLit:
		switch n.Kind {
		case token.INT:
			v, err := strconv.ParseInt(n.Value, 0, 64)
			if err != nil {
				return 0, err
			}
			return int(v), nil

		case token.FLOAT:
			fv, err := strconv.ParseFloat(n.Value, 64)
			if err != nil {
				return 0, err
			}
			if math.IsNaN(fv) || math.IsInf(fv, 0) {
				return 0, fmt.Errorf("invalid number")
			}
			if fv != math.Trunc(fv) {
				return 0, fmt.Errorf("not an integer value")
			}
			if fv < 1 || fv > math.MaxInt {
				return 0, fmt.Errorf("out of range (must be >= 1)")
			}
			return int(fv), nil

		default:
			return 0, fmt.Errorf("not an integer value")
		}

	case *ast.ParenExpr:
		return evalAST(n.X)

	case *ast.UnaryExpr:
		x, err := evalAST(n.X)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case token.ADD:
			return x, nil
		case token.SUB:
			return -x, nil
		default:
			return 0, fmt.Errorf("unsupported unary operator: %s", n.Op)
		}

	case *ast.BinaryExpr:
		x, err := evalAST(n.X)
		if err != nil {
			return 0, err
		}
		y, err := evalAST(n.Y)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case token.ADD:
			return x + y, nil
		case token.SUB:
			return x - y, nil
		case token.MUL:
			return x * y, nil
		case token.QUO:
			if y == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return x / y, nil
		case token.REM:
			if y == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			return x % y, nil
		default:
			return 0, fmt.Errorf("unsupported binary operator: %s", n.Op)
		}

	default:
		return 0, fmt.Errorf("unsupported expression")
	}
}
