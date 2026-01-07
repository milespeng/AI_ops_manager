
docker run -d --name mysql-ops-manager -p 3306:3306 -e MYSQL_ROOT_PASSWORD=123456 -e MYSQL_DATABASE=ops_manager -v mysql-data:/var/lib/mysql --restart unless-stopped mysql:8.0