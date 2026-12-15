// Optional measurement driver for the trusted BenchmarkORC loop fixture.
#include "llvm/ExecutionEngine/Orc/LLJIT.h"
#include "llvm/ExecutionEngine/Orc/ExecutionUtils.h"
#include "llvm/IRReader/IRReader.h"
#include "llvm/Support/SourceMgr.h"
#include "llvm/Support/TargetSelect.h"
#include <chrono>
#include <cstdio>

using Clock = std::chrono::steady_clock;

static double ns(Clock::time_point start, Clock::time_point end) {
    return std::chrono::duration<double, std::nano>(end - start).count();
}

int main(int argc, char **argv) {
    if (argc != 2) return 2;
    const auto start = Clock::now();
    llvm::InitializeNativeTarget();
    llvm::InitializeNativeTargetAsmPrinter();
    llvm::ExitOnError check;
    auto jit = check(llvm::orc::LLJITBuilder().create());
    jit->getMainJITDylib().addGenerator(check(
        llvm::orc::DynamicLibrarySearchGenerator::GetForCurrentProcess(
            jit->getDataLayout().getGlobalPrefix())));
    const auto ready = Clock::now();
    auto ctx = std::make_unique<llvm::LLVMContext>();
    llvm::SMDiagnostic diag;
    auto mod = llvm::parseIRFile(argv[1], diag, *ctx);
    if (!mod) {
        diag.print(argv[0], llvm::errs());
        return 1;
    }
    const auto parsed = Clock::now();
    check(jit->addIRModule(llvm::orc::ThreadSafeModule(std::move(mod), std::move(ctx))));
    auto run = check(jit->lookup("monkey")).toPtr<int64_t (*)()>();
    if (run() != 499500) return 1;
    const auto warm = Clock::now();
    constexpr int repeats = 100000;
    for (int i = 0; i < repeats; ++i) {
        if (run() != 499500) return 1;
    }
    const auto end = Clock::now();
    std::printf("setup_ns %.0f parse_ns %.0f compile_and_first_ns %.0f warm_ns_per_run %.2f\n",
        ns(start, ready), ns(ready, parsed), ns(parsed, warm), ns(warm, end) / repeats);
}
