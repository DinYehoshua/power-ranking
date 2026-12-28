.PHONY: test audit check render-one batch derivatives

test:
	python3 -m unittest discover -s tests -v

audit:
	python3 tools/audit_assets.py

check: test
	python3 -m compileall -q render_flag.py batch_process.py tools tests

# Example: make render-one CODE=il
render-one:
	python3 render_flag.py --input flags/svg/$(CODE).svg \
		--texture grunge_texture.jpg --output output/$(CODE).png

batch:
	python3 batch_process.py

derivatives:
	python3 tools/make_web_derivatives.py
