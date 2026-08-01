from flask import Blueprint, jsonify
hello_world_blueprint = Blueprint('hello_world', __name__)
@hello_world_blueprint.route('/hello-world', methods=['GET'])
def hello_world():
    # TO DO: implement API endpoint logic
    return jsonify({'message': 'Hello, World!'})
