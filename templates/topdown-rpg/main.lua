-- LoveForge project entry point. The engine lives in runtime/src and
-- can be refreshed with `loveforge update-runtime .`.
package.path = "runtime/?.lua;runtime/?/init.lua;" .. package.path
require("src.game").boot()
