pipeline {
    agent any
    options { skipDefaultCheckout(true); disableConcurrentBuilds() }

    environment {
        DEPLOY = 'true'
        DOCKER_IMAGE = 'ardzix/tt-stock-management'
        DOCKER_REGISTRY_CREDENTIALS = 'ard-dockerhub'
    }

    stages {
        stage('Checkout Code') {
            steps {
                deleteDir()
                checkout scm
            }
        }

        stage('Build Docker Image') {
            steps {
                script {
                    env.RELEASE_COMMIT = sh(script: 'git rev-parse HEAD', returnStdout: true).trim()
                    env.RELEASE_IMAGE = "${DOCKER_IMAGE}:b${BUILD_NUMBER}-${env.RELEASE_COMMIT.take(12)}"
                    docker.build(env.RELEASE_IMAGE, "--label org.opencontainers.image.revision=${env.RELEASE_COMMIT} .")
                }
            }
        }

        stage('Push Docker Image') {
            steps {
                script {
                    docker.withRegistry('https://index.docker.io/v1/', DOCKER_REGISTRY_CREDENTIALS) {
                        docker.image(env.RELEASE_IMAGE).push()
                    }
                }
            }
        }

        stage('Deploy to Swarm (VPS)') {
            when { expression { env.DEPLOY.toBoolean() } }
            steps {
                withCredentials([sshUserPrivateKey(credentialsId: 'stag-arnatech-sa-01', keyFileVariable: 'SSH_KEY_FILE')]) {
                    sh '''
                        set -eu
                        set +x
                        ssh -i "$SSH_KEY_FILE" -o IdentitiesOnly=yes -o BatchMode=yes -o StrictHostKeyChecking=yes \\
                            -o UserKnownHostsFile=deploy/ssh_known_hosts -o GlobalKnownHostsFile=/dev/null \\
                            root@172.105.124.43 bash -s -- "$RELEASE_IMAGE" "$RELEASE_COMMIT" < deploy/swarm.sh
                    '''
                }
            }
        }
    }

    post {
        success { echo 'Deployment successful!' }
        failure { echo 'Pipeline failed.' }
    }
}
