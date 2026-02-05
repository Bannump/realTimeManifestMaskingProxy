// Data Plane: high-performance manifest transformation using std::string_view
// Avoids expensive copies; industry-grade SCTE-35 masking for P99 latency.

#include <string>
#include <string_view>
#include <chrono>
#include <cstdint>

extern "C" {

// C interface for Go CGO
char* transform_manifest_go(const char* manifest_c, int mask_scte, int64_t* out_len);
void free_manifest_go(char* p);
}

namespace manifest {

std::string transform_manifest(std::string_view manifest, bool mask_scte) {
    std::string result(manifest);

    if (mask_scte) {
        const std::string_view target = "#EXT-X-SCTE35";
        size_t pos = 0;
        while (pos < result.size()) {
            size_t found = result.find(target, pos);
            if (found == std::string::npos) break;
            for (size_t i = 0; i < target.length(); ++i) {
                result[found + i] = ' ';
            }
            pos = found + target.length();
        }
    }
    return result;
}

} // namespace manifest

extern "C" {

char* transform_manifest_go(const char* manifest_c, int mask_scte, int64_t* out_len) {
    if (!manifest_c || !out_len) return nullptr;
    std::string_view sv(manifest_c);
    std::string out = manifest::transform_manifest(sv, mask_scte != 0);
    *out_len = static_cast<int64_t>(out.size());
    char* buf = static_cast<char*>(malloc(out.size() + 1));
    if (!buf) return nullptr;
    out.copy(buf, out.size());
    buf[out.size()] = '\0';
    return buf;
}

void free_manifest_go(char* p) {
    free(p);
}

}
