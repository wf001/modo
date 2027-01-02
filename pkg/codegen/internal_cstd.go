package codegen

import (
	"github.com/llir/llvm/ir"
	"github.com/llir/llvm/ir/types"

	mTypes "github.com/wf001/modo/pkg/types"
)

func declarePrintf(
	module *ir.Module,
	internal *mTypes.Internal,
) {
	printfFunc := module.NewFunc(
		"printf",
		types.Void,
		ir.NewParam("format", types.I8Ptr),
	)
	printfFunc.Sig.Variadic = true

	internal.Cstd.Printf = printfFunc

}
func declareMalloc(
	module *ir.Module,
	internal *mTypes.Internal,
) {
	mallocFunc := module.NewFunc(
		"malloc",
		types.I8Ptr,
	)

	internal.Cstd.Malloc = mallocFunc

}
func declareMemcpy(
	module *ir.Module,
	internal *mTypes.Internal,
) {

	memcpyFunc := module.NewFunc(
		"llvm.memcpy.p0i8.p0i8.i64",
		types.Void,
		ir.NewParam("", types.I8Ptr),
		ir.NewParam("", types.I8Ptr),
		ir.NewParam("", types.I64),
		ir.NewParam("", types.I1),
	)
	internal.Cstd.Memcpy = memcpyFunc
}
func declareStrcmp(
	module *ir.Module,
	internal *mTypes.Internal,
) {

	memcpyFunc := module.NewFunc(
		"strcmp",
		types.I1,
		ir.NewParam("", types.I8Ptr),
		ir.NewParam("", types.I8Ptr),
	)
	internal.Cstd.Strcmp = memcpyFunc
}

// errx prints the message to stderr and exits with the given status.
func declareErrx(
	module *ir.Module,
	internal *mTypes.Internal,
) {
	errxFunc := module.NewFunc(
		"errx",
		types.Void,
		ir.NewParam("status", types.I32),
		ir.NewParam("format", types.I8Ptr),
	)
	errxFunc.Sig.Variadic = true

	internal.Cstd.Errx = errxFunc
}

func declareCstd(ir *ir.Module, internal *mTypes.Internal) {
	declarePrintf(ir, internal)
	declareMalloc(ir, internal)
	declareMemcpy(ir, internal)
	declareStrcmp(ir, internal)
	declareErrx(ir, internal)
}
