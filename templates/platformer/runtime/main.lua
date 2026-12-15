-- LoveForge project entry point. This file is intentionally tiny: the
-- engine lives in runtime/src and can be updated with `loveforge
-- update-runtime`.
package.path = "runtime/?.lua;runtime/?/init.lua;" .. package.path
require("src.game").boot()
