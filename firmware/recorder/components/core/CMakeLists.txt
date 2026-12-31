# Plain C with no IDF headers, so test/ can build the same sources with gcc.
idf_component_register(SRC_DIRS "src" INCLUDE_DIRS "include")
