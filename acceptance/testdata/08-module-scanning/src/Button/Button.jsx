import s from './index.module.scss';

const Button = ({ size, isActive }) => {
	return (
		<button className={`${s.btn} ${s['btn--' + size]} ${isActive ? s['active'] : ''}`}>
			Click me
			<span className='thumbsUp'>:Thumbs Up:</span>
		</button>
	);
};

export default Button;
