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

func declareWrite(
	module *ir.Module,
	internal *mTypes.Internal,
) {
	internal.Cstd.Write = module.NewFunc(
		"write",
		types.I64,
		ir.NewParam("fd", types.I32),
		ir.NewParam("buf", types.I8Ptr),
		ir.NewParam("count", types.I64),
	)
}
func declareExit(
	module *ir.Module,
	internal *mTypes.Internal,
) {
	internal.Cstd.Exit = module.NewFunc(
		"exit",
		types.Void,
		ir.NewParam("status", types.I32),
	)
}

func declareCstd(ir *ir.Module, internal *mTypes.Internal) {
	declarePrintf(ir, internal)
	declareMalloc(ir, internal)
	declareMemcpy(ir, internal)
	declareStrcmp(ir, internal)
	declareWrite(ir, internal)
	declareExit(ir, internal)
}
