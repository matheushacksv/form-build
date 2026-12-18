#!/bin/sh
# Deploy on the server: pull main, rebuild the images and update the stack.
# Called by GitHub Actions through an SSH key that can only run this script
# (forced command in /root/.ssh/authorized_keys); can also be run by hand.
set -eu

# everything inside a function: the shell reads it whole before running,
# so the git pull below can safely replace this very file
main() {
	cd /opt/form-builder

	# one deploy at a time, even with two pushes in a row
	exec 9>/tmp/form-builder-deploy.lock
	flock 9

	echo "==> git pull"
	git pull --ff-only

	echo "==> build"
	docker build -t form-api:latest ./app
	docker build -t form-web:latest ./web

	# optional settings, but the stack needs the file to exist
	[ -f .env.api ] || (umask 077 && touch .env.api)

	echo "==> deploy"
	docker stack deploy -c docker-compose.prod.yml form-builder

	# the tag is always "latest", --force makes swarm restart with the new image;
	# it waits for the service to converge (healthchecks) and fails the deploy if it doesn't
	docker service update --force --image form-api:latest form-builder_api
	docker service update --force --image form-web:latest form-builder_web

	echo "==> done: $(git log --oneline -1)"
}

main
