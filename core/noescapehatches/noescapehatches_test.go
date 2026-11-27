package noescapehatches_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-escape-hatches/core/noescapehatches"
)

func TestAnImportOfUnsafeIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "example.com/unsafeuse")
}

func TestALinknameDirectiveIsReportedBesideTheUnsafeImportItNeeds(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "example.com/linkname")
}

func TestAnAssemblyFileAndTheFunctionWithNoGoBodyAreReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "example.com/assembly")
}

func TestAnImportOfCIsReported(t *testing.T) {
	t.Setenv("CGO_ENABLED", "1")
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "example.com/cgo")
}

func TestReflectionAndTheStandardLibrarysCodePass(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "example.com/clean")
}

func TestTheStandardLibrarysOwnUseOfUnsafeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.New(), "strings", "reflect", "sync/atomic")
}
