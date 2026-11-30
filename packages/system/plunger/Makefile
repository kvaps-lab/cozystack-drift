export NAME=plunger
export NAMESPACE=cozy-plunger

include ../../../hack/common-envs.mk
include ../../../hack/package.mk

.PHONY: test
test:
	helm unittest .

image:
	docker buildx build --file images/plunger/Containerfile ../../../ \
		$(call image-tags,plunger,v$(COZYSTACK_VERSION)) \
		$(call cache-args,plunger) \
		--metadata-file images/plunger.json \
		$(BUILDX_ARGS)
	IMAGE="$(REGISTRY)/plunger:$(IMAGE_TAG)@$$(yq e '."containerimage.digest"' images/plunger.json -o json -r)" \
		yq -i '.image = strenv(IMAGE)' values.yaml
	rm -f images/plunger.json
