package noescapehatches_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/ianflanagan1/go-analyzer-no-escape-hatches/noescapehatches"
)

func TestAnImportOfUnsafeIsReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/unsafeuse")
}

func TestALinknameDirectiveIsReportedBesideTheUnsafeImportItNeeds(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/linkname")
}

func TestAnAssemblyFileAndTheFunctionWithNoGoBodyAreReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/assembly")
}

func TestAnImportOfUnsafeIsReportedInAFileThatClaimsToBeCgosOutputInAPackageWithoutCgo(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/fakecgo")
}

func TestAnUnsafePointerIsReportedOncePerFileInAFileThatDoesNotImportUnsafe(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/unsafevalue")
}

func TestAnImportOfCIsReported(t *testing.T) {
	t.Setenv("CGO_ENABLED", "1")
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/cgo")
}

func TestReflectionAndTheStandardLibrarysCodePass(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "example.com/clean")
}

func TestTheStandardLibrarysOwnUseOfUnsafeIsNotReported(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), noescapehatches.NewAnalyzer(), "strings", "reflect", "sync/atomic")
}
