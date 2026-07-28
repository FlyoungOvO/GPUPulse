import Foundation
import GPUPulseCore

private var failures: [String] = []

private func check(_ condition: @autoclosure () -> Bool, _ message: String) {
    if !condition() {
        failures.append(message)
    }
}

private func checkParser() {
    let output = """
    0, GPU-a, NVIDIA GeForce RTX Test, 0, 44852, 49140, 32, 28.20, 450.00
    1, GPU-b, NVIDIA GeForce RTX Test, 76, 2048, 49140, 61, 220.10, 450.00
    __GPU_PROCESSES__
    GPU-a\t3505905\talice\tVLLM::Worker_TP0\t44500
    GPU-b\t42\tbob\tpython\t1900
    """

    do {
        let snapshot = try NvidiaSMIParser.parse(output, host: "gpu-main", latencyMilliseconds: 83)
        check(snapshot.gpus.count == 2, "two GPUs should be parsed")
        check(snapshot.gpus[0].activity == .reserved, "allocated idle GPU should be reserved")
        check(snapshot.gpus[0].owners == ["alice"], "owner should be associated by GPU UUID")
        check(snapshot.gpus[1].activity == .active, "76% GPU should be active")
        check(snapshot.latencyMilliseconds == 83, "latency should be preserved")
    } catch {
        failures.append("parser unexpectedly failed: \(error)")
    }
}

private func checkClassification() {
    let freeOutput = """
    0, GPU-free, NVIDIA RTX Test, 0, 15, 49140, 30, 18.16, 300.00
    __GPU_PROCESSES__
    """
    let reservedOutput = """
    0, GPU-reserved, NVIDIA GeForce RTX Test, 0, 40000, 49140, 33, 24.00, 450.00
    __GPU_PROCESSES__
    """

    do {
        let free = try NvidiaSMIParser.parse(freeOutput, host: "gpu-free")
        let reserved = try NvidiaSMIParser.parse(reservedOutput, host: "gpu-busy")
        check(free.gpus[0].activity == .free, "15 MiB idle GPU should be free")
        check(reserved.gpus[0].activity == .reserved, "40 GiB allocation must not be free")
    } catch {
        failures.append("classification fixture failed: \(error)")
    }
}

private func checkValidation() {
    check(HostAliasValidator.normalized("  gpu-lab  ") == "gpu-lab", "host should be trimmed")
    check(HostAliasValidator.normalized("gpu-user@example-host") == "gpu-user@example-host", "user@host should pass")
    check(HostAliasValidator.normalized("-oProxyCommand=bad") == nil, "option-like host should fail")
    check(HostAliasValidator.normalized("gpu;touch") == nil, "shell fragment should fail")
}

checkParser()
checkClassification()
checkValidation()

if failures.isEmpty {
    print("GPUPulseCoreChecks: all checks passed")
} else {
    failures.forEach {
        FileHandle.standardError.write(Data("FAIL: \($0)\n".utf8))
    }
    exit(1)
}
