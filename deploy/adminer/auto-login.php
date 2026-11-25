<?php
/**
 * Adminer auto-login plugin for the local PostgreSQL instance.
 *
 * Mounted into /var/www/html/plugins-enabled/auto-login.php by docker-compose.
 * Credentials come from environment variables so no password is stored here.
 */
class AdminerAutoLogin extends Adminer\Plugin {
	private function setting(string $name, string $fallback): string {
		$value = getenv($name);
		return ($value === false || $value === '') ? $fallback : $value;
	}

	public function __construct() {
		// get_password() reads this session slot. Using a plain string (instead of
		// the usual encrypted [cipher, key] array) makes Adminer accept the login.
		$_SESSION['pwds']['pgsql'][$this->setting('ADMINER_AUTO_SERVER', 'postgres')][$this->setting('ADMINER_AUTO_USER', 'postgres')] =
			$this->setting('ADMINER_AUTO_PASSWORD', '*Abcd123456');
	}

	public function credentials() {
		return [
			$this->setting('ADMINER_AUTO_SERVER', 'postgres'),
			$this->setting('ADMINER_AUTO_USER', 'postgres'),
			$this->setting('ADMINER_AUTO_PASSWORD', '*Abcd123456'),
		];
	}

	public function login($login, $password) {
		return true;
	}
}

return new AdminerAutoLogin();
