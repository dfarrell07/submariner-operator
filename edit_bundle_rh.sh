#!/bin/bash

# --- Define your new image repositories and tags here ---
declare -A IMAGE_OVERRIDES
IMAGE_OVERRIDES=(
    ["submariner-operator"]="registry.redhat.io/rhacm2/submariner-rhel9-operator@sha256:9bd4cce195d28beee61f1adf9144b16c4de4c14bb5b5c4046921b730d758ae93"
    ["submariner-gateway"]="registry.redhat.io/rhacm2/submariner-gateway-rhel9@sha256:5e822b12b5aadaa08a2f95b879be911455607a9c04922a641625515f955dc9ca"
    ["submariner-route-agent"]="registry.redhat.io/rhacm2/submariner-route-agent-rhel9@sha256:2e18b858f09e7595a89c4dc6ea5a85f8c5952f581b769093bfaab8156bab0813"
    ["submariner-globalnet"]="registry.redhat.io/rhacm2/submariner-globalnet-rhel9@sha256:2217d9128fe50d61d1dff48b588113b5267002f72d025b1b6fbf87a1c2e670d1"
    ["lighthouse-agent"]="registry.redhat.io/rhacm2/lighthouse-agent-rhel9@sha256:6b4d34e7a40b21cf464e2f42cef21ef72a69ae8a3f4e7600a7bd85aa689117d9"
    ["lighthouse-coredns"]="registry.redhat.io/rhacm2/lighthouse-coredns-rhel9@sha256:0885c82cd09105a078d4308b4ec1047b96f3cbf1fd555a1c90a8b053befee27e"
    ["subctl"]="registry.redhat.io/rhacm2/subctl-rhel9@sha256:26d0d02519bd9d226a0e8a7a92fc5c829c2d350f4139bdc1c989798d222a1d3f"
    ["nettest"]="registry.redhat.io/rhacm2/nettest-rhel9@sha256:5783a00c386858d1eb45f224431d07d40bb9be746de965e7b129ee30969d4014"
)
# ---------------------------------------------------------

INPUT_FILE="bundle/manifests/submariner.clusterserviceversion.yaml"

if [ ! -f "$INPUT_FILE" ]; then
    echo "Error: Input file '$INPUT_FILE' not found."
    exit 1
fi

echo "✅ Modifying '$INPUT_FILE' in-place..."

# Iterate through the images that need to be replaced
for key in "${!IMAGE_OVERRIDES[@]}"; do
    new_image="${IMAGE_OVERRIDES[$key]}"
    found_and_replaced=false
    echo "--- Processing: $key ---"

    # STRATEGY 1: Handle `relatedImages` and main container `image:` fields
    # Here, the 'image:' line comes just BEFORE the 'name:' line.
    # The '|| true' prevents the script from exiting if grep finds nothing.
    line_before=$(grep -B 1 "name: ${key}" "$INPUT_FILE" | head -n 1 || true)
    if [[ "$line_before" == *"image:"* ]]; then
        old_image_url=$(echo "$line_before" | awk -F'image: ' '{print $2}')
        if [[ -n "$old_image_url" ]]; then
            # The -i flag modifies the file in-place. Note: On macOS/BSD, you may need to use -i ''.
            sed -i "s#$old_image_url#$new_image#g" "$INPUT_FILE"
            echo "  - Replaced: $old_image_url"
            found_and_replaced=true
        fi
    fi

    # STRATEGY 2: Handle `env:` variable section
    # Here, the 'value:' line comes just AFTER the 'name:' line.
    env_var_name="RELATED_IMAGE_${key}"
    line_after=$(grep -A 1 "name: ${env_var_name}" "$INPUT_FILE" | tail -n 1 || true)
    if [[ "$line_after" == *"value:"* ]]; then
        old_image_url=$(echo "$line_after" | awk -F'value: ' '{print $2}')
        if [[ -n "$old_image_url" ]]; then
            sed -i "s#$old_image_url#$new_image#g" "$INPUT_FILE"
            echo "  - Replaced: $old_image_url"
            found_and_replaced=true
        fi
    fi

    if [ "$found_and_replaced" = false ]; then
        echo "  - WARNING: Could not find a replaceable image URL for key '$key'."
    fi
done

echo -e "\n✅ Replacement complete. '$INPUT_FILE' has been modified."
