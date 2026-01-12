FONTBUILDER_DOCKER_IMAGE := handwritingbot-fontbuilder:latest
ROOT_DIR                 := $(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))
TMP_DIR                  := $(ROOT_DIR)/fonts/.tmp

fonts_prepare:
	@cd $(ROOT_DIR)
	docker buildx build -t $(FONTBUILDER_DOCKER_IMAGE) -f fonts/Dockerfile --load .

fonts_download:
	mkdir -p $(TMP_DIR)
	curl -so "$(TMP_DIR)/Caveat-Regular-Cyrillic.woff2"    "https://fonts.gstatic.com/s/caveat/v23/WnznHAc5bAfYB2QRah7pcpNvOx-pjfJ9eIGpYT5Kmgq3s84t.woff2"
	curl -so "$(TMP_DIR)/Caveat-Regular-CyrillicExt.woff2" "https://fonts.gstatic.com/s/caveat/v23/WnznHAc5bAfYB2QRah7pcpNvOx-pjfJ9eIipYT5Kmgq3s84t.woff2"
	curl -so "$(TMP_DIR)/Caveat-Regular-Latin.woff2"       "https://fonts.gstatic.com/s/caveat/v23/WnznHAc5bAfYB2QRah7pcpNvOx-pjfJ9eIupYT5Kmgq3s84t.woff2"
	curl -so "$(TMP_DIR)/Caveat-Regular-LatinExt.woff2"    "https://fonts.gstatic.com/s/caveat/v23/WnznHAc5bAfYB2QRah7pcpNvOx-pjfJ9eIWpYT5Kmgq3sw.woff2"

fonts_convert: fonts_prepare
	docker run --rm -v "$(TMP_DIR):/fonts" $(FONTBUILDER_DOCKER_IMAGE) python3 -c \
		"from fontTools.ttLib import woff2; import brotli; woff2.decompress('/fonts/Caveat-Regular-Latin.woff2','/fonts/Caveat-Regular-Latin.ttf')"
	docker run --rm -v "$(TMP_DIR):/fonts" $(FONTBUILDER_DOCKER_IMAGE) python3 -c \
		"from fontTools.ttLib import woff2; import brotli; woff2.decompress('/fonts/Caveat-Regular-LatinExt.woff2','/fonts/Caveat-Regular-LatinExt.ttf')"
	docker run --rm -v "$(TMP_DIR):/fonts" $(FONTBUILDER_DOCKER_IMAGE) python3 -c \
		"from fontTools.ttLib import woff2; import brotli; woff2.decompress('/fonts/Caveat-Regular-Cyrillic.woff2','/fonts/Caveat-Regular-Cyrillic.ttf')"
	docker run --rm -v "$(TMP_DIR):/fonts" $(FONTBUILDER_DOCKER_IMAGE) python3 -c \
		"from fontTools.ttLib import woff2; import brotli; woff2.decompress('/fonts/Caveat-Regular-CyrillicExt.woff2','/fonts/Caveat-Regular-CyrillicExt.ttf')"

fonts_merge: fonts_prepare
	docker run --rm -v "$(TMP_DIR):/fonts" $(FONTBUILDER_DOCKER_IMAGE) fonttools merge \
		'/fonts/Caveat-Regular-Latin.ttf' \
		'/fonts/Caveat-Regular-LatinExt.ttf' \
		'/fonts/Caveat-Regular-Cyrillic.ttf' \
		'/fonts/Caveat-Regular-CyrillicExt.ttf' \
		--output-file='/fonts/Caveat-Regular.ttf'
	cp "$(TMP_DIR)/Caveat-Regular.ttf" "$(ROOT_DIR)/internal/renderer/fonts/Caveat-Regular.ttf"

fonts: fonts_download fonts_convert fonts_merge
