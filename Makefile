.PHONY: run build vet go-test test audit check render-one batch derivatives thumbnails audit-derivatives qa

run:
	go run .

build:
	go build -o power-ranking .

vet:
	go vet ./...

go-test:
	go test ./...

test:
	python3 -m unittest discover -s tests -v

audit:
	python3 tools/audit_assets.py

check: vet go-test test
	python3 -m compileall -q tools tests

# Example: make render-one CODE=il
render-one:
	python3 tools/flags/render_flag.py --input assets/flags/svg/$(CODE).svg \
		--texture assets/textures/grunge_texture.jpg --output output/$(CODE).png

batch:
	python3 tools/flags/batch_process.py

derivatives:
	python3 tools/make_web_derivatives.py

thumbnails:
	python3 tools/make_thumbnails.py

audit-derivatives:
	python3 tools/audit_derivatives.py

qa:
	cd qa && npm install && npm run qa
