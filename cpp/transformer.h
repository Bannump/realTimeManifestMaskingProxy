#ifndef TRANSFORMER_H
#define TRANSFORMER_H

#include <string>
#include <string_view>

namespace manifest {

std::string transform_manifest(std::string_view manifest, bool mask_scte);

}

#endif
