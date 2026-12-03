#!/bin/sh -ex

TARGET=$1

. $(dirname $0)/env
: ${INSTANCE_NAME:?}

# aqua installed on the GCE instance.
# The aqua version is the same as GitHub Actions.
AQUA_INSTALLER_COMMIT=611554c6f0137ba41c8dd15aca8bee82504ea461 # v4.1.1
AQUA_INSTALLER_SHA256=c0acde4802a1edd8b8201fd4cc1f0e52700cd4feb875f9c9793381b5b0ca2065
AQUA_VERSION=$(sed -n 's/^ *aqua_version: *//p' $(dirname $0)/../.github/actions/aqua/action.yaml)
: ${AQUA_VERSION:?}

# Create GCE instance
$GCLOUD compute instances delete ${INSTANCE_NAME} --zone ${ZONE} || true
$GCLOUD compute instances create ${INSTANCE_NAME} \
  --zone ${ZONE} \
  --machine-type ${MACHINE_TYPE} \
  --image vmx-enabled \
  --boot-disk-type ${DISK_TYPE} \
  --boot-disk-size ${BOOT_DISK_SIZE} \
  --local-ssd interface=scsi \
  --metadata block-project-ssh-keys=TRUE \
  --no-service-account \
  --no-scopes

# Run multi-host test
for i in $(seq 300); do
  if $GCLOUD compute ssh --zone=${ZONE} cybozu@${INSTANCE_NAME} --command=date 2>/dev/null; then
    break
  fi
  sleep 1
done

cat >run.sh <<EOF
#!/bin/sh -e

# mkfs and mount local SSD on /var/scratch
mkfs -t ext4 -F /dev/disk/by-id/google-local-ssd-0
mkdir -p /var/scratch
mount -t ext4 /dev/disk/by-id/google-local-ssd-0 /var/scratch
chmod 1777 /var/scratch

# Run mtest
GOPATH=\$HOME/go
export GOPATH
PATH=/usr/local/go/bin:\$GOPATH/bin:\$PATH
export PATH

# Download Go modules through Takumi Guard.
GOPROXY=https://golang.flatt.tech
export GOPROXY
NETRC=/home/cybozu/.netrc
export NETRC

# Install aqua to manage CLI tools such as cfssl.
# Set AQUA_ROOT_DIR explicitly so that aqua-installer, PATH, and the allowed policy
# use the same directory regardless of the environment given by sudo.
AQUA_ROOT_DIR=\$HOME/.local/share/aquaproj-aqua
export AQUA_ROOT_DIR
curl -sSfL -o /tmp/aqua-installer https://raw.githubusercontent.com/aquaproj/aqua-installer/${AQUA_INSTALLER_COMMIT}/aqua-installer
echo "${AQUA_INSTALLER_SHA256}  /tmp/aqua-installer" | sha256sum -c -
chmod +x /tmp/aqua-installer
/tmp/aqua-installer -v ${AQUA_VERSION}
PATH=\$AQUA_ROOT_DIR/bin:\$PATH
export PATH

git clone https://github.com/${GITHUB_REPOSITORY} \
    \$HOME/go/src/github.com/${GITHUB_REPOSITORY}
cd \$HOME/go/src/github.com/${GITHUB_REPOSITORY}
git checkout -qf ${GITHUB_SHA}

cd mtest
cp /assets/ubuntu-*.img .
make setup
make placemat
sleep 3
exec make test TARGET="${TARGET}"
EOF
chmod +x run.sh

NETRC_FILE=$(mktemp)
if grep -q '^machine golang\.flatt\.tech ' "$HOME/.netrc" 2>/dev/null; then
  grep '^machine golang\.flatt\.tech ' "$HOME/.netrc" > ${NETRC_FILE}
  $GCLOUD compute scp --zone=${ZONE} ${NETRC_FILE} cybozu@${INSTANCE_NAME}:.netrc
fi
rm -f ${NETRC_FILE}

$GCLOUD compute scp --zone=${ZONE} run.sh cybozu@${INSTANCE_NAME}:
set +e
$GCLOUD compute ssh --zone=${ZONE} cybozu@${INSTANCE_NAME} --command='sudo /home/cybozu/run.sh'
RET=$?

exit $RET
