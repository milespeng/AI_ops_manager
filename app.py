from flask import Flask, render_template, request, redirect, url_for, jsonify
from flask_sqlalchemy import SQLAlchemy
from datetime import datetime

app = Flask(__name__)
app.config['SQLALCHEMY_DATABASE_URI'] = 'sqlite:///ops_resources.db'
app.config['SQLALCHEMY_TRACK_MODIFICATIONS'] = False
db = SQLAlchemy(app)

# 主机模型
class Host(db.Model):
    id = db.Column(db.Integer, primary_key=True)
    hostname = db.Column(db.String(100), nullable=False)
    ip = db.Column(db.String(50), nullable=False, unique=True)
    os = db.Column(db.String(100))
    cpu = db.Column(db.String(50))
    memory = db.Column(db.String(50))
    disk = db.Column(db.String(50))
    location = db.Column(db.String(100))
    status = db.Column(db.String(20), default='正常')
    created_at = db.Column(db.DateTime, default=datetime.utcnow)
    updated_at = db.Column(db.DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)

# 数据库模型
class Database(db.Model):
    id = db.Column(db.Integer, primary_key=True)
    name = db.Column(db.String(100), nullable=False)
    type = db.Column(db.String(50), nullable=False)  # MySQL, PostgreSQL, MongoDB等
    version = db.Column(db.String(50))
    host_id = db.Column(db.Integer, db.ForeignKey('host.id'))
    port = db.Column(db.Integer)
    status = db.Column(db.String(20), default='正常')
    created_at = db.Column(db.DateTime, default=datetime.utcnow)
    updated_at = db.Column(db.DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)

# CDN模型
class CDN(db.Model):
    id = db.Column(db.Integer, primary_key=True)
    name = db.Column(db.String(100), nullable=False)  # CDN名称
    provider = db.Column(db.String(50), nullable=False)  # CDN提供商
    domain = db.Column(db.String(255), nullable=False, unique=True)  # 域名
    cdn_domain = db.Column(db.String(255), nullable=False)  # CDN加速域名
    creator = db.Column(db.String(50), nullable=False, default='system')  # 创建者
    manager = db.Column(db.String(50), nullable=False, default='system')  # 管理者
    status = db.Column(db.String(20), default='正常')
    created_at = db.Column(db.DateTime, default=datetime.utcnow)
    updated_at = db.Column(db.DateTime, default=datetime.utcnow, onupdate=datetime.utcnow)

# 初始化数据库
with app.app_context():
    db.create_all()
    
    # 添加一些示例数据
    if Host.query.count() == 0:
        hosts = [
            Host(hostname='web-server-01', ip='192.168.1.100', os='CentOS 7.9', cpu='8核', memory='16GB', disk='500GB', location='机房A'),
            Host(hostname='db-server-01', ip='192.168.1.101', os='Ubuntu 20.04', cpu='16核', memory='64GB', disk='2TB', location='机房A'),
            Host(hostname='test-server-01', ip='192.168.1.102', os='Windows Server 2019', cpu='4核', memory='8GB', disk='200GB', location='机房B'),
        ]
        db.session.add_all(hosts)
        db.session.commit()
    
    if Database.query.count() == 0:
        databases = [
            Database(name='web_db', type='MySQL', version='8.0.28', host_id=1, port=3306),
            Database(name='user_db', type='PostgreSQL', version='14.3', host_id=2, port=5432),
            Database(name='log_db', type='MongoDB', version='5.0.8', host_id=1, port=27017),
        ]
        db.session.add_all(databases)
        db.session.commit()
    
    if CDN.query.count() == 0:
        cdns = [
            CDN(name='主站CDN', provider='阿里云', domain='example.com', cdn_domain='example.cdn.aliyun.com', creator='admin', manager='admin'),
            CDN(name='图片CDN', provider='腾讯云', domain='img.example.com', cdn_domain='img.example.cdn.qcloud.com', creator='admin', manager='admin'),
            CDN(name='视频CDN', provider='百度云', domain='video.example.com', cdn_domain='video.example.cdn.baidubce.com', creator='admin', manager='admin'),
        ]
        db.session.add_all(cdns)
        db.session.commit()

@app.route('/')
def index():
    return render_template('index.html')

# 主机管理路由
@app.route('/hosts')
def hosts():
    host_list = Host.query.all()
    return render_template('hosts.html', hosts=host_list)

@app.route('/hosts/add', methods=['GET', 'POST'])
def add_host():
    if request.method == 'POST':
        hostname = request.form['hostname']
        ip = request.form['ip']
        os = request.form['os']
        cpu = request.form['cpu']
        memory = request.form['memory']
        disk = request.form['disk']
        location = request.form['location']
        status = request.form['status']
        
        new_host = Host(
            hostname=hostname,
            ip=ip,
            os=os,
            cpu=cpu,
            memory=memory,
            disk=disk,
            location=location,
            status=status
        )
        
        db.session.add(new_host)
        db.session.commit()
        return redirect(url_for('hosts'))
    
    return render_template('add_host.html')

@app.route('/hosts/edit/<int:id>', methods=['GET', 'POST'])
def edit_host(id):
    host = Host.query.get_or_404(id)
    if request.method == 'POST':
        host.hostname = request.form['hostname']
        host.ip = request.form['ip']
        host.os = request.form['os']
        host.cpu = request.form['cpu']
        host.memory = request.form['memory']
        host.disk = request.form['disk']
        host.location = request.form['location']
        host.status = request.form['status']
        
        db.session.commit()
        return redirect(url_for('hosts'))
    
    return render_template('edit_host.html', host=host)

@app.route('/hosts/delete/<int:id>')
def delete_host(id):
    host = Host.query.get_or_404(id)
    db.session.delete(host)
    db.session.commit()
    return redirect(url_for('hosts'))

# 数据库管理路由
@app.route('/databases')
def databases():
    db_list = Database.query.all()
    hosts = Host.query.all()
    host_dict = {host.id: host.hostname for host in hosts}
    return render_template('databases.html', databases=db_list, host_dict=host_dict)

@app.route('/databases/add', methods=['GET', 'POST'])
def add_database():
    hosts = Host.query.all()
    if request.method == 'POST':
        name = request.form['name']
        type = request.form['type']
        version = request.form['version']
        host_id = request.form['host_id']
        port = request.form['port']
        status = request.form['status']
        
        new_db = Database(
            name=name,
            type=type,
            version=version,
            host_id=host_id,
            port=port,
            status=status
        )
        
        db.session.add(new_db)
        db.session.commit()
        return redirect(url_for('databases'))
    
    return render_template('add_database.html', hosts=hosts)

@app.route('/databases/edit/<int:id>', methods=['GET', 'POST'])
def edit_database(id):
    db_item = Database.query.get_or_404(id)
    hosts = Host.query.all()
    if request.method == 'POST':
        db_item.name = request.form['name']
        db_item.type = request.form['type']
        db_item.version = request.form['version']
        db_item.host_id = request.form['host_id']
        db_item.port = request.form['port']
        db_item.status = request.form['status']
        
        db.session.commit()
        return redirect(url_for('databases'))
    
    return render_template('edit_database.html', database=db_item, hosts=hosts)

@app.route('/databases/delete/<int:id>')
def delete_database(id):
    db_item = Database.query.get_or_404(id)
    db.session.delete(db_item)
    db.session.commit()
    return redirect(url_for('databases'))

# CDN管理路由
@app.route('/cdns')
def cdns():
    cdn_list = CDN.query.all()
    return render_template('cdns.html', cdns=cdn_list)

@app.route('/cdns/add', methods=['GET', 'POST'])
def add_cdn():
    if request.method == 'POST':
        name = request.form['name']
        provider = request.form['provider']
        domain = request.form['domain']
        cdn_domain = request.form['cdn_domain']
        creator = request.form['creator']
        manager = request.form['manager']
        status = request.form['status']
        
        new_cdn = CDN(
            name=name,
            provider=provider,
            domain=domain,
            cdn_domain=cdn_domain,
            creator=creator,
            manager=manager,
            status=status
        )
        
        db.session.add(new_cdn)
        db.session.commit()
        return redirect(url_for('cdns'))
    
    return render_template('add_cdn.html')

@app.route('/cdns/edit/<int:id>', methods=['GET', 'POST'])
def edit_cdn(id):
    cdn = CDN.query.get_or_404(id)
    if request.method == 'POST':
        cdn.name = request.form['name']
        cdn.provider = request.form['provider']
        cdn.domain = request.form['domain']
        cdn.cdn_domain = request.form['cdn_domain']
        cdn.manager = request.form['manager']
        cdn.status = request.form['status']
        
        db.session.commit()
        return redirect(url_for('cdns'))
    
    return render_template('edit_cdn.html', cdn=cdn)

@app.route('/cdns/delete/<int:id>')
def delete_cdn(id):
    cdn = CDN.query.get_or_404(id)
    db.session.delete(cdn)
    db.session.commit()
    return redirect(url_for('cdns'))

# API路由（用于前端交互）
@app.route('/api/hosts')
def api_hosts():
    hosts = Host.query.all()
    return jsonify([{
        'id': host.id,
        'hostname': host.hostname,
        'ip': host.ip,
        'os': host.os,
        'cpu': host.cpu,
        'memory': host.memory,
        'disk': host.disk,
        'location': host.location,
        'status': host.status,
        'created_at': host.created_at.isoformat(),
        'updated_at': host.updated_at.isoformat()
    } for host in hosts])

@app.route('/api/databases')
def api_databases():
    databases = Database.query.all()
    return jsonify([{
        'id': db.id,
        'name': db.name,
        'type': db.type,
        'version': db.version,
        'host_id': db.host_id,
        'port': db.port,
        'status': db.status,
        'created_at': db.created_at.isoformat(),
        'updated_at': db.updated_at.isoformat()
    } for db in databases])

@app.route('/api/cdns')
def api_cdns():
    cdns = CDN.query.all()
    return jsonify([{
        'id': cdn.id,
        'name': cdn.name,
        'provider': cdn.provider,
        'domain': cdn.domain,
        'cdn_domain': cdn.cdn_domain,
        'creator': cdn.creator,
        'manager': cdn.manager,
        'status': cdn.status,
        'created_at': cdn.created_at.isoformat(),
        'updated_at': cdn.updated_at.isoformat()
    } for cdn in cdns])

if __name__ == '__main__':
    app.run(debug=True, host='0.0.0.0', port=5000)